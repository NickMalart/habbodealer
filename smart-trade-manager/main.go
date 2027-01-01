package main

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	g "xabbo.b7c.io/goearth"
	gencoding "xabbo.b7c.io/goearth/encoding"
	"xabbo.b7c.io/goearth/shockwave/in"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	PhaseIdle         = "Idle"
	PhaseOpen         = "Open"
	PhaseAccepting    = "Accept Phase"
	PhaseBothAccepted = "Both Accepted"
	PhaseConfirming   = "Confirmation Phase"
	PhaseCompleted    = "Completed"
	PhaseClosed       = "Closed"
)

type ParsedUsers28User struct {
	Username     string `json:"username"`
	TradeID      int    `json:"trade_id"`
	TradeIDRaw   string `json:"trade_id_raw,omitempty"`
	ChatID       int    `json:"chat_id"`
	ChatIDRaw    string `json:"chat_id_raw,omitempty"`
	EntityID     string `json:"entity_id,omitempty"`
	Figure       string `json:"figure,omitempty"`
	Sex          string `json:"sex,omitempty"`
	Motto        string `json:"motto,omitempty"`
	TokenHex     string `json:"token_hex,omitempty"`
	RawNameBlock string `json:"raw_name_block,omitempty"`
}

type TradeItem struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type TradeState struct {
	Connected        bool        `json:"connected"`
	Active           bool        `json:"active"`
	PartnerName      string      `json:"partnerName"`
	PartnerID        int         `json:"partnerId"`
	Stage            string      `json:"stage"`
	OurAccepted      bool        `json:"ourAccepted"`
	PartnerAccepted  bool        `json:"partnerAccepted"`
	BothAccepted     bool        `json:"bothAccepted"`
	ConfirmPhase     bool        `json:"confirmPhase"`
	OurConfirmed     bool        `json:"ourConfirmed"`
	PartnerConfirmed bool        `json:"partnerConfirmed"`
	OurItems         []TradeItem `json:"ourItems"`
	PartnerItems     []TradeItem `json:"partnerItems"`
	OurItemCount     int         `json:"ourItemCount"`
	PartnerItemCount int         `json:"partnerItemCount"`
	Logs             []string    `json:"logs"`
}

type App struct {
	ctx context.Context
	ext *g.Ext

	mu        sync.Mutex
	connected bool

	// Active trade state
	active           bool
	partnerName      string
	partnerID        int
	stage            string
	ourAccepted      bool
	partnerAccepted  bool
	bothAccepted     bool
	confirmPhase     bool
	ourConfirmed     bool
	partnerConfirmed bool

	allItems         []TradeItem
	ourItems         []TradeItem
	partnerItems     []TradeItem
	ourAddedPayloads [][]byte

	// Room user lookup
	usersByTradeID map[int]string
	usersByChatID  map[int]string

	logs []string
}

// lastAddWasOurs tracks outgoing TRADE_ADDITEM_OUT (#72) so the next TRADE_ITEMS_IN (#108)
// attributes newly added items to our side vs the partner's side.
var lastAddWasOurs int32

func NewApp() *App {
	return &App{
		stage:          PhaseIdle,
		usersByTradeID: make(map[int]string),
		usersByChatID:  make(map[int]string),
		logs:           []string{"Smart Trade Manager ready. Waiting for G-Earth..."},
	}
}

func (a *App) addLog(msg string) {
	line := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg)
	log.Println(line)
	a.mu.Lock()
	a.logs = append(a.logs, line)
	if len(a.logs) > 60 {
		trimmed := make([]string, 60)
		copy(trimmed, a.logs[len(a.logs)-60:])
		a.logs = trimmed
	}
	a.mu.Unlock()
	a.emitState()
}

func (a *App) emitState() {
	if a.ctx == nil {
		return
	}
	go runtime.EventsEmit(a.ctx, "stateUpdate", a.GetState())
}

func countItems(items []TradeItem) int {
	total := 0
	for _, it := range items {
		total += it.Quantity
	}
	return total
}

func (a *App) GetState() TradeState {
	a.mu.Lock()
	defer a.mu.Unlock()

	ourCopy := make([]TradeItem, len(a.ourItems))
	copy(ourCopy, a.ourItems)

	partnerCopy := make([]TradeItem, len(a.partnerItems))
	copy(partnerCopy, a.partnerItems)

	logsCopy := make([]string, len(a.logs))
	copy(logsCopy, a.logs)

	return TradeState{
		Connected:        a.connected,
		Active:           a.active,
		PartnerName:      a.partnerName,
		PartnerID:        a.partnerID,
		Stage:            a.stage,
		OurAccepted:      a.ourAccepted,
		PartnerAccepted:  a.partnerAccepted,
		BothAccepted:     a.bothAccepted,
		ConfirmPhase:     a.confirmPhase,
		OurConfirmed:     a.ourConfirmed,
		PartnerConfirmed: a.partnerConfirmed,
		OurItems:         ourCopy,
		PartnerItems:     partnerCopy,
		OurItemCount:     countItems(ourCopy),
		PartnerItemCount: countItems(partnerCopy),
		Logs:             logsCopy,
	}
}

func (a *App) ClearLogs() TradeState {
	a.mu.Lock()
	a.logs = []string{}
	a.mu.Unlock()
	a.emitState()
	return a.GetState()
}

func decodeLeadingVL64(data []byte) (int, bool) {
	if len(data) == 0 {
		return 0, false
	}
	n := gencoding.VL64DecodeLen(data[0])
	if n <= 0 || n > 6 || n > len(data) {
		return 0, false
	}
	v := gencoding.VL64Decode(data[:n])
	if v <= 0 {
		return 0, false
	}
	return v, true
}

func diffItems(all []TradeItem, subtract []TradeItem) []TradeItem {
	subQty := make(map[string]int, len(subtract))
	for _, it := range subtract {
		subQty[it.Name] += it.Quantity
	}
	allQty := make(map[string]int, len(all))
	names := make([]string, 0, len(all))
	for _, it := range all {
		if allQty[it.Name] == 0 {
			names = append(names, it.Name)
		}
		allQty[it.Name] += it.Quantity
	}
	sort.Strings(names)
	res := make([]TradeItem, 0, len(names))
	for _, n := range names {
		rem := allQty[n] - subQty[n]
		if rem > 0 {
			res = append(res, TradeItem{Name: n, Quantity: rem})
		}
	}
	return res
}

var tradeItemTokenRe = regexp.MustCompile(`[a-z][a-z0-9_.-]+`)

// parseTradeItemsPacket parses Habbo Origins Shockwave/Keystone TRADE_ITEMS_IN (#108)
// packets into sorted {Name, Quantity} entries.
func parseTradeItemsPacket(data []byte) []TradeItem {
	if len(data) == 0 {
		return nil
	}
	lower := strings.ToLower(string(data))
	for _, fig := range []string{"hd-", "hr-", "ch-", "lg-", "sh-"} {
		if strings.Contains(lower, fig) {
			return nil
		}
	}

	fields := bytes.Split(data, []byte{0x02})
	counts := make(map[string]int)
	used := make(map[int]bool)

	cleanItemName := func(raw string) (string, int) {
		s := strings.TrimSpace(raw)
		if idx := strings.LastIndex(s, "{"); idx != -1 {
			s = s[idx+1:]
		} else if idx := strings.LastIndex(s, "|"); idx != -1 {
			s = s[idx+1:]
		}
		qty := 1
		if star := strings.LastIndex(s, "*"); star != -1 {
			if n, err := strconv.Atoi(strings.TrimSpace(s[star+1:])); err == nil && n > 0 {
				qty = n
				s = s[:star]
			}
		}
		s = strings.ToLower(strings.TrimSpace(s))
		matches := tradeItemTokenRe.FindAllString(s, -1)
		if len(matches) == 0 {
			return "", 0
		}
		best := matches[0]
		for _, m := range matches[1:] {
			if len(m) > len(best) {
				best = m
			}
		}
		if len(best) < 2 {
			return "", 0
		}
		return best, qty
	}

	// Primary pass: floor ("II" marker -> name at i-2) & wall ("wall_" marker -> name at i-1)
	for i := 0; i < len(fields); i++ {
		field := string(fields[i])
		nameIdx := -1
		if strings.HasPrefix(field, "II") && i >= 2 {
			nameIdx = i - 2
		} else if strings.HasPrefix(field, "wall_") && i >= 1 {
			nameIdx = i - 1
		}
		if nameIdx >= 0 && !used[nameIdx] {
			used[nameIdx] = true
			if name, qty := cleanItemName(string(fields[nameIdx])); name != "" {
				counts[name] += qty
			}
		}
	}

	// Fallback pass for non-standard payloads
	if len(counts) == 0 {
		for _, f := range fields {
			s := strings.TrimSpace(string(f))
			if s == "" || (!strings.Contains(s, "_") && !strings.Contains(s, "{") && !strings.Contains(s, "|")) {
				continue
			}
			if name, qty := cleanItemName(s); name != "" && strings.Contains(name, "_") {
				counts[name] += qty
			}
		}
	}

	if len(counts) == 0 {
		return nil
	}
	names := make([]string, 0, len(counts))
	for n := range counts {
		names = append(names, n)
	}
	sort.Strings(names)
	items := make([]TradeItem, 0, len(names))
	for _, n := range names {
		items = append(items, TradeItem{Name: n, Quantity: counts[n]})
	}
	return items
}

func (a *App) resetTradeLocked(stage string) {
	a.active = false
	a.partnerName = ""
	a.partnerID = 0
	a.stage = stage
	a.ourAccepted = false
	a.partnerAccepted = false
	a.bothAccepted = false
	a.confirmPhase = false
	a.ourConfirmed = false
	a.partnerConfirmed = false
	a.allItems = nil
	a.ourItems = nil
	a.partnerItems = nil
	a.ourAddedPayloads = nil
	atomic.StoreInt32(&lastAddWasOurs, 0)
}

func (a *App) evaluateStageLocked() {
	if !a.active {
		return
	}
	if a.ourAccepted && a.partnerAccepted {
		a.bothAccepted = true
	}
	switch {
	case a.confirmPhase:
		a.stage = PhaseConfirming
	case a.bothAccepted:
		a.stage = PhaseBothAccepted
	case a.ourAccepted || a.partnerAccepted:
		a.stage = PhaseAccepting
	default:
		a.stage = PhaseOpen
	}
}

func (a *App) applyTradeItemsLocked(allItems []TradeItem, wasOurAdd bool) {
	prevAll := make(map[string]int, len(a.allItems))
	for _, it := range a.allItems {
		prevAll[it.Name] += it.Quantity
	}
	newAll := make(map[string]int, len(allItems))
	for _, it := range allItems {
		newAll[it.Name] += it.Quantity
	}

	ourMap := make(map[string]int, len(a.ourItems))
	for _, it := range a.ourItems {
		ourMap[it.Name] += it.Quantity
	}

	// Attribute newly added quantities when triggered by our TRADE_ADDITEM_OUT (#72)
	if wasOurAdd {
		for name, q := range newAll {
			delta := q - prevAll[name]
			if delta > 0 {
				ourMap[name] += delta
			}
		}
	}

	// Clamp our items to the actual totals in the trade window (in case items were removed)
	for name, q := range ourMap {
		if total, ok := newAll[name]; !ok || total <= 0 {
			delete(ourMap, name)
		} else if q > total {
			ourMap[name] = total
		}
	}

	ourNames := make([]string, 0, len(ourMap))
	for n := range ourMap {
		ourNames = append(ourNames, n)
	}
	sort.Strings(ourNames)

	nextOur := make([]TradeItem, 0, len(ourNames))
	for _, n := range ourNames {
		if ourMap[n] > 0 {
			nextOur = append(nextOur, TradeItem{Name: n, Quantity: ourMap[n]})
		}
	}

	a.allItems = allItems
	a.ourItems = nextOur
	a.partnerItems = diffItems(allItems, nextOur)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	a.ext = g.NewExt(g.ExtInfo{
		Title:       "Smart Trade Manager",
		Description: "Live trade monitor showing active trade status, stage, and items from each side",
		Version:     "1.0.0",
		Author:      "Dubbo",
	})

	// Shockwave / Keystone trade headers
	a.ext.Headers().Add("TRADE_OPEN_IN", g.Header{Dir: g.In, Value: 104})
	a.ext.Headers().Add("TRADE_ITEMS_IN", g.Header{Dir: g.In, Value: 108})
	a.ext.Headers().Add("TRADE_ACCEPT_IN", g.Header{Dir: g.In, Value: 109})
	a.ext.Headers().Add("TRADE_CLOSE_IN", g.Header{Dir: g.In, Value: 110})
	a.ext.Headers().Add("TRADE_CONFIRM_IN", g.Header{Dir: g.In, Value: 111})
	a.ext.Headers().Add("TRADE_COMPLETED_IN", g.Header{Dir: g.In, Value: 112})

	a.ext.Headers().Add("G_USRS", g.Header{Dir: g.Out, Value: 61})
	a.ext.Headers().Add("TRADE_UNACCEPT_OUT", g.Header{Dir: g.Out, Value: 68})
	a.ext.Headers().Add("TRADE_ACCEPT_OUT", g.Header{Dir: g.Out, Value: 69})
	a.ext.Headers().Add("TRADE_CLOSE_OUT", g.Header{Dir: g.Out, Value: 70})
	a.ext.Headers().Add("TRADE_ADDITEM_OUT", g.Header{Dir: g.Out, Value: 72})
	a.ext.Headers().Add("GETSPACENODEUSERS", g.Header{Dir: g.Out, Value: 154})
	a.ext.Headers().Add("TRADE_CONFIRM_ACCEPT_OUT", g.Header{Dir: g.Out, Value: 402})
	a.ext.Headers().Add("TRADE_CONFIRM_DECLINE_OUT", g.Header{Dir: g.Out, Value: 403})
	a.ext.Headers().Add("TRADE_REMOVE_ITEM_OUT", g.Header{Dir: g.Out, Value: 405})

	a.ext.Activated(func() {
		if a.ctx != nil {
			runtime.WindowShow(a.ctx)
		}
	})

	a.ext.Connected(func(e g.ConnectArgs) {
		a.mu.Lock()
		a.connected = true
		a.mu.Unlock()
		a.addLog(fmt.Sprintf("Connected to G-Earth (%s:%d).", e.Host, e.Port))
	})

	a.ext.Disconnected(func() {
		a.mu.Lock()
		a.connected = false
		a.resetTradeLocked(PhaseIdle)
		a.mu.Unlock()
		a.addLog("Disconnected from G-Earth.")
	})

	a.ext.Intercept(in.USERS, in.SPACENODEUSERS).With(a.handleRoomUsers)
	a.ext.Intercept(g.In.Id("TRADE_OPEN_IN")).With(a.handleTradeOpen)
	a.ext.Intercept(g.Out.Id("TRADE_ADDITEM_OUT")).With(a.handleOurAddItemOut)
	a.ext.Intercept(g.Out.Id("TRADE_REMOVE_ITEM_OUT")).With(a.handleOurRemoveItemOut)
	a.ext.Intercept(g.In.Id("TRADE_ITEMS_IN")).With(a.handleTradeItems)
	a.ext.Intercept(g.In.Id("TRADE_ACCEPT_IN")).With(a.handlePartnerAccept)
	a.ext.Intercept(g.Out.Id("TRADE_ACCEPT_OUT")).With(a.handleOurAcceptOut)
	a.ext.Intercept(g.Out.Id("TRADE_UNACCEPT_OUT")).With(a.handleOurUnacceptOut)
	a.ext.Intercept(g.In.Id("TRADE_CONFIRM_IN")).With(a.handleConfirmPhaseStarted)
	a.ext.Intercept(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT")).With(a.handleOurConfirmOut)
	a.ext.Intercept(g.Out.Id("TRADE_CONFIRM_DECLINE_OUT")).With(a.handleTradeCloseOut)
	a.ext.Intercept(g.In.Id("TRADE_CLOSE_IN")).With(a.handleTradeClose)
	a.ext.Intercept(g.Out.Id("TRADE_CLOSE_OUT")).With(a.handleTradeCloseOut)
	a.ext.Intercept(g.In.Id("TRADE_COMPLETED_IN")).With(a.handleTradeCompleted)

	go a.ext.Run()
}

func (a *App) handleRoomUsers(e *g.Intercept) {
	if e == nil || e.Packet == nil {
		return
	}
	users, err := ParseUsers28(e.Packet.Data)
	if err != nil || len(users) == 0 {
		return
	}
	a.mu.Lock()
	for _, u := range users {
		name := strings.TrimSpace(u.Username)
		if name == "" {
			continue
		}
		if u.TradeID > 0 {
			a.usersByTradeID[u.TradeID] = name
		}
		if u.ChatID >= 0 {
			a.usersByChatID[u.ChatID] = name
		}
	}
	if a.active && a.partnerID > 0 && strings.HasPrefix(a.partnerName, "User #") {
		if name, ok := a.usersByTradeID[a.partnerID]; ok && name != "" {
			a.partnerName = name
		} else if name, ok := a.usersByChatID[a.partnerID]; ok && name != "" {
			a.partnerName = name
		}
	}
	a.mu.Unlock()
	a.emitState()
}

func (a *App) handleTradeOpen(e *g.Intercept) {
	if e == nil || e.Packet == nil {
		return
	}
	partnerID, _ := decodeLeadingVL64(e.Packet.Data)

	a.mu.Lock()
	a.resetTradeLocked(PhaseOpen)
	a.active = true
	a.partnerID = partnerID

	partnerName := fmt.Sprintf("User #%d", partnerID)
	unresolved := true
	if name, ok := a.usersByTradeID[partnerID]; ok && name != "" {
		partnerName = name
		unresolved = false
	} else if name, ok := a.usersByChatID[partnerID]; ok && name != "" {
		partnerName = name
		unresolved = false
	}
	a.partnerName = partnerName
	a.mu.Unlock()

	a.addLog(fmt.Sprintf("Trade opened with %s.", partnerName))

	if unresolved && a.ext != nil {
		go func() {
			a.ext.Send(g.Out.Id("G_USRS"))
			a.ext.Send(g.Out.Id("GETSPACENODEUSERS"))
		}()
	}
}

func (a *App) recordOurAddedPayloadLocked(data []byte) {
	if len(data) == 0 {
		return
	}
	cp := make([]byte, len(data))
	copy(cp, data)
	a.ourAddedPayloads = append(a.ourAddedPayloads, cp)
}

func (a *App) removeOurAddedPayloadLocked(data []byte) {
	if len(data) == 0 {
		return
	}
	for i := len(a.ourAddedPayloads) - 1; i >= 0; i-- {
		if bytes.Equal(a.ourAddedPayloads[i], data) {
			a.ourAddedPayloads = append(a.ourAddedPayloads[:i], a.ourAddedPayloads[i+1:]...)
			return
		}
	}
}

func (a *App) handleOurAddItemOut(e *g.Intercept) {
	atomic.StoreInt32(&lastAddWasOurs, 1)
	if e == nil || e.Packet == nil || len(e.Packet.Data) == 0 {
		return
	}
	a.mu.Lock()
	a.recordOurAddedPayloadLocked(e.Packet.Data)
	a.mu.Unlock()
}

func (a *App) handleOurRemoveItemOut(e *g.Intercept) {
	if e == nil || e.Packet == nil || len(e.Packet.Data) == 0 {
		return
	}
	a.mu.Lock()
	if !a.ourConfirmed {
		a.removeOurAddedPayloadLocked(e.Packet.Data)
	}
	a.mu.Unlock()
}

func (a *App) handleTradeItems(e *g.Intercept) {
	if e == nil || e.Packet == nil {
		return
	}
	parsed := parseTradeItemsPacket(e.Packet.Data)
	wasOurAdd := atomic.SwapInt32(&lastAddWasOurs, 0) == 1

	a.mu.Lock()
	if !a.active {
		if len(parsed) == 0 {
			a.mu.Unlock()
			return
		}
		a.active = true
		if a.partnerName == "" {
			a.partnerName = "Partner"
		}
		a.stage = PhaseOpen
	}

	a.applyTradeItemsLocked(parsed, wasOurAdd)

	if !a.confirmPhase && (a.ourAccepted || a.partnerAccepted || a.bothAccepted) {
		a.ourAccepted = false
		a.partnerAccepted = false
		a.bothAccepted = false
		a.evaluateStageLocked()
	}

	ourCnt := countItems(a.ourItems)
	partnerCnt := countItems(a.partnerItems)
	a.mu.Unlock()

	a.addLog(fmt.Sprintf("Items updated — You: %d, Partner: %d", ourCnt, partnerCnt))
}

func (a *App) handlePartnerAccept(e *g.Intercept) {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return
	}
	a.partnerAccepted = true
	a.evaluateStageLocked()
	both := a.bothAccepted
	a.mu.Unlock()

	if both {
		a.addLog("Partner accepted — both parties accepted.")
	} else {
		a.addLog("Partner accepted (Stage 1).")
	}
}

func (a *App) handleOurAcceptOut(e *g.Intercept) {
	a.mu.Lock()
	if !a.active || a.ourAccepted {
		a.mu.Unlock()
		return
	}
	a.ourAccepted = true
	a.evaluateStageLocked()
	both := a.bothAccepted
	a.mu.Unlock()

	if both {
		a.addLog("You accepted — both parties accepted.")
	} else {
		a.addLog("You accepted (Stage 1).")
	}
}

func (a *App) handleOurUnacceptOut(e *g.Intercept) {
	a.mu.Lock()
	if !a.active || a.confirmPhase {
		a.mu.Unlock()
		return
	}
	a.ourAccepted = false
	a.bothAccepted = false
	a.evaluateStageLocked()
	a.mu.Unlock()
	a.addLog("You unaccepted (Stage 1).")
}

func (a *App) handleConfirmPhaseStarted(e *g.Intercept) {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return
	}
	a.ourAccepted = true
	a.partnerAccepted = true
	a.bothAccepted = true
	a.confirmPhase = true
	a.evaluateStageLocked()
	a.mu.Unlock()

	a.addLog("Confirmation phase started (Stage 2) — ready to confirm.")
}

// Payload for TRADE_ADDITEM_OUT (#72, wire header "AH"): 41 48 6f 5c 5f 50 49 -> payload 6f 5c 5f 50 49 ("o\_PI")
var confirmTradeAddItemPayload = []byte{0x6f, 0x5c, 0x5f, 0x50, 0x49}

func (a *App) ConfirmTrade() string {
	a.mu.Lock()
	if !a.connected || a.ext == nil {
		a.mu.Unlock()
		return "not connected to G-Earth"
	}
	if !a.active || !a.confirmPhase {
		a.mu.Unlock()
		return "trade is not in confirmation phase"
	}
	if a.ourConfirmed {
		a.mu.Unlock()
		return "already confirmed"
	}

	a.ourConfirmed = true
	a.evaluateStageLocked()
	a.mu.Unlock()

	atomic.StoreInt32(&lastAddWasOurs, 1)
	a.ext.Send(g.Out.Id("TRADE_ADDITEM_OUT"), confirmTradeAddItemPayload)
	a.ext.Send(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT"))

	a.addLog("Sent TRADE_ADDITEM (#72, o\\_PI) followed by TRADE_CONFIRM_ACCEPT (#402).")
	return "ok"
}

func (a *App) handleOurConfirmOut(e *g.Intercept) {
	a.mu.Lock()
	if !a.active || a.ourConfirmed {
		a.mu.Unlock()
		return
	}
	a.confirmPhase = true
	a.ourConfirmed = true
	a.evaluateStageLocked()
	a.mu.Unlock()

	a.addLog("You confirmed (Stage 2).")
}

func (a *App) handleTradeClose(e *g.Intercept) {
	a.mu.Lock()
	partner := a.partnerName
	a.resetTradeLocked(PhaseClosed)
	a.mu.Unlock()

	if partner != "" {
		a.addLog(fmt.Sprintf("Trade with %s closed.", partner))
	} else {
		a.addLog("Trade closed.")
	}
}

func (a *App) handleTradeCloseOut(e *g.Intercept) {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return
	}
	partner := a.partnerName
	a.resetTradeLocked(PhaseClosed)
	a.mu.Unlock()

	if partner != "" {
		a.addLog(fmt.Sprintf("You closed the trade with %s.", partner))
	} else {
		a.addLog("You closed the trade.")
	}
}

func (a *App) handleTradeCompleted(e *g.Intercept) {
	a.mu.Lock()
	partner := a.partnerName
	a.resetTradeLocked(PhaseCompleted)
	a.mu.Unlock()

	if partner != "" {
		a.addLog(fmt.Sprintf("Trade with %s completed!", partner))
	} else {
		a.addLog("Trade completed!")
	}
}

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:             "Smart Trade Manager",
		Width:             560,
		Height:            540,
		MinWidth:          480,
		MinHeight:         440,
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		OnStartup:         app.startup,
		Bind:              []interface{}{app},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 20, B: 28, A: 1},
	})

	if err != nil {
		log.Fatal(err)
	}
}
