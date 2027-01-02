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
	P1Enabled        bool        `json:"p1Enabled"`
	P3Armed          bool        `json:"p3Armed"`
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

	// P1 double-confirm (TRICK_MAP §T1v3/P1): when enabled, ConfirmTrade schedules
	// replicas of the outgoing #402 confirm. Default ON; toggled from the UI.
	p1Enabled bool

	// P3 strip-on-partner-confirm (TRICK_MAP §T1v3/P3): when armed, the moment the
	// partner's #109 arrives while we are in the confirm phase, STM synthesizes
	// TRADE_REMOVE_ITEM (#405) packets from our captured add payloads — provoking
	// the known server-side trade RESET at the fastest achievable timing.
	p3StripArmed bool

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
		p1Enabled:      true,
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
		P1Enabled:        a.p1Enabled,
		P3Armed:          a.p3StripArmed,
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
	// Preserve a pending P3 arm across reopen-style resets (PhaseOpen); only
	// terminal lifecycle stages (close/complete/disconnect) consume the arm.
	if stage != PhaseOpen {
		a.p3StripArmed = false
	}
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
	observed405 := fmt.Sprintf("%x", e.Packet.Data)
	if !a.ourConfirmed {
		a.removeOurAddedPayloadLocked(e.Packet.Data)
	}
	a.mu.Unlock()
	a.addLog(fmt.Sprintf("Observed our #405 remove (payload=%s).", observed405))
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
	raw := ""
	if e != nil && e.Packet != nil && len(e.Packet.Data) > 0 {
		raw = fmt.Sprintf("%x", e.Packet.Data)
	}
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return
	}
	a.partnerAccepted = true
	a.evaluateStageLocked()
	both := a.bothAccepted

	// P3 auto-strip trigger: ANY partner #109 arriving once we are already in the
	// confirm phase is a partner commitment (their stage-2 final confirm, or a
	// re-accept after a server-side reset) — fire regardless of whether WE have
	// confirmed yet. Confirmed live 2027-01-02: the partner's final confirm
	// surfaces as S>C 109 ("Partner accepted — both parties accepted."), which
	// arrives AFTER our own #402 when we click first. One-shot: disarm on fire.
	var stripPayloads [][]byte
	if a.p3StripArmed && a.confirmPhase && len(a.ourAddedPayloads) > 0 {
		stripPayloads = a.snapshotAddedPayloadsLocked()
		a.p3StripArmed = false
	}
	a.mu.Unlock()

	if both {
		a.addLog("Partner accepted — both parties accepted." + p3RawSuffix(raw))
	} else {
		a.addLog("Partner accepted (Stage 1)." + p3RawSuffix(raw))
	}

	if stripPayloads != nil {
		a.addLog(fmt.Sprintf("P3 TRIGGER: partner confirmed while %d item(s) on our side — firing strip (405) now.", len(stripPayloads)))
		go a.fireStripRemove(stripPayloads)
	}
}

// p3RawSuffix renders a bracketed payload-hex diagnostic suffix for journal lines.
func p3RawSuffix(hex string) string {
	if hex == "" {
		return ""
	}
	return fmt.Sprintf(" [payload=%s]", hex)
}

// p3TimedStrip is the P3 fallback trigger: if the arm is still intact this long
// after the confirm phase opened, fire the strip anyway (the partner's final
// confirm may be packet-silent).
func (a *App) p3TimedStrip() {
	time.Sleep(p3TripwireDelay)
	a.mu.Lock()
	fire := a.p3StripArmed && a.active && a.confirmPhase && !a.ourConfirmed && len(a.ourAddedPayloads) > 0
	var payloads [][]byte
	if fire {
		payloads = a.snapshotAddedPayloadsLocked()
		a.p3StripArmed = false
	}
	a.mu.Unlock()
	if !fire {
		return
	}
	a.addLog("P3 TRIPWIRE FIRED: no partner-109 event observed — executing timed strip.")
	a.fireStripRemove(payloads)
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
	raw := ""
	if e != nil && e.Packet != nil && len(e.Packet.Data) > 0 {
		raw = fmt.Sprintf("%x", e.Packet.Data)
	}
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
	scheduleTripwire := a.p3StripArmed && len(a.ourAddedPayloads) > 0
	a.mu.Unlock()

	a.addLog("Confirmation phase started (Stage 2) — ready to confirm." + p3RawSuffix(raw))
	if scheduleTripwire {
		a.addLog(fmt.Sprintf("P3 TRIPWIRE SET: auto-strip fires in %s unless a partner-109 beats it.", p3TripwireDelay))
		go a.p3TimedStrip()
	}
}

// Payload for TRADE_ADDITEM_OUT (#72, wire header "AH"): 41 48 6f 5c 5f 50 49 -> payload 6f 5c 5f 50 49 ("o\_PI")
var confirmTradeAddItemPayload = []byte{0x6f, 0x5c, 0x5f, 0x50, 0x49}

// P1 double-confirm tuning (TRICK_MAP §T1v3/P1): the genuine #402 goes out on
// click, then p1DupCopies replicas follow, p1DupSpacing apart (+50ms, +100ms).
// One-shot by construction: the burst only ever originates from a Confirm click.
const (
	p1DupCopies  = 2
	p1DupSpacing = 50 * time.Millisecond
)

// P3 timed tripwire: the partner's FINAL stage-2 confirm appears to produce no
// distinct S>C packet on Origins (2027-01-02 forensics: zero 109s observed after
// 111 in a live confirm phase). So besides the partner-109 trigger, the armed
// auto-strip also fires this long after S>C 111 — whichever comes first.
const p3TripwireDelay = 6 * time.Second

// P3 auto-confirm: this long after the strip volley, STM sends OUR bare #402 so
// every armed run executes the full modified-offer settlement test (strip ->
// commit) with identical timing, no human coordination needed.
const p3PostStripConfirmDelay = 1500 * time.Millisecond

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

	a.mu.Lock()
	fireP1 := a.p1Enabled && a.connected && a.ext != nil
	a.mu.Unlock()

	atomic.StoreInt32(&lastAddWasOurs, 1)
	a.ext.Send(g.Out.Id("TRADE_ADDITEM_OUT"), confirmTradeAddItemPayload)
	a.ext.Send(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT"))

	if fireP1 {
		a.addLog("P1 ARMED: #402 sent; scheduling dup x2 at +50ms / +100ms.")
		go a.sendConfirmReplicas()
	} else {
		a.addLog("Sent TRADE_ADDITEM (#72, o\\_PI) followed by TRADE_CONFIRM_ACCEPT (#402).")
	}
	return "ok"
}

// sendConfirmReplicas executes the P1 payload (TRICK_MAP §T1v3/P1): re-fire the
// final confirm (#402) p1DupCopies times, one p1DupSpacing apart, so the server
// observes three near-simultaneous confirm packets from a single user click.
// Runs in its own goroutine; every replica is journaled with its nominal offset.
func (a *App) sendConfirmReplicas() {
	hdr := g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT")
	for i := 1; i <= p1DupCopies; i++ {
		time.Sleep(p1DupSpacing)
		a.mu.Lock()
		ok := a.connected && a.ext != nil
		a.mu.Unlock()
		if !ok {
			a.addLog("P1 DUP aborted (disconnected before delivery).")
			return
		}
		a.ext.Send(hdr)
		a.addLog(fmt.Sprintf("P1 DUP %d/%d: #402 re-sent (+%dms).", i, p1DupCopies, int64(i)*p1DupSpacing.Milliseconds()))
	}
}

// SetP1DoubleConfirm toggles the P1 replica burst on ConfirmTrade (default: ON).
// Bound to the frontend checkbox; state is mirrored through TradeState.P1Enabled.
func (a *App) SetP1DoubleConfirm(enabled bool) bool {
	a.mu.Lock()
	a.p1Enabled = enabled
	a.mu.Unlock()
	if enabled {
		a.addLog("P1 double-confirm ENABLED (each Confirm = #402 + 2 replicas @ +50/+100ms).")
	} else {
		a.addLog("P1 double-confirm DISABLED (single plain confirm).")
	}
	return enabled
}

// snapshotAddedPayloadsLocked returns a shallow-copy snapshot of the payloads we
// recorded from our own #72 ADDITEM packets. Elements are already private copies
// (made in recordOurAddedPayloadLocked), so sending them later is safe.
func (a *App) snapshotAddedPayloadsLocked() [][]byte {
	out := make([][]byte, len(a.ourAddedPayloads))
	copy(out, a.ourAddedPayloads)
	return out
}

// fireStripRemove re-fires TRADE_REMOVE_ITEM (#405) for every item we offered,
// using the exact payload bytes captured from our own #72 packets (header-map
// note: "#72 body ≡ 405"). 30 ms stagger mimics human removal cadence.
func (a *App) fireStripRemove(payloads [][]byte) {
	hdr := g.Out.Id("TRADE_REMOVE_ITEM_OUT")
	for i, p := range payloads {
		a.mu.Lock()
		ok := a.active && a.connected && a.ext != nil
		a.mu.Unlock()
		if !ok {
			a.addLog("P3 STRIP aborted (trade ended or disconnected).")
			return
		}
		a.ext.Send(hdr, p)
		a.addLog(fmt.Sprintf("P3 STRIP %d/%d: #405 sent, payload=%x", i+1, len(payloads), p))
		time.Sleep(30 * time.Millisecond)
	}
	a.mu.Lock()
	if a.active {
		a.ourAddedPayloads = nil // consumed: prevents stale re-fires of spent adds
	}
	a.mu.Unlock()
	a.addLog("P3 STRIP volley done — AUTOCONFIRM scheduled: our bare #402 follows in 1.5s (modified-offer settlement test). Watch for 112 vs accept-reset.")

	// P3 auto-confirm: complete the strip->commit sequence automatically so each
	// trial has identical timing. Bare #402 only (no P1 burst, no o_PI add).
	time.Sleep(p3PostStripConfirmDelay)
	a.mu.Lock()
	ok := a.active && a.connected && a.ext != nil && a.confirmPhase && !a.ourConfirmed
	if ok {
		a.ourConfirmed = true
		a.evaluateStageLocked()
	}
	a.mu.Unlock()
	if !ok {
		a.addLog("P3 AUTOCONFIRM skipped (trade no longer confirmable — closed/completed/already confirmed).")
		return
	}
	a.ext.Send(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT"))
	a.addLog("P3 AUTOCONFIRM: bare #402 sent 1.5s after strip — IF 112 COMPLETES, the server settled stale consent = LIVE-F-002 class.")
}

// P3 FLIP: trailing-strip gap. Commit #402 goes FIRST, the #405 strip follows
// this long behind — aiming settlement into the gap before the modification
// propagates/revokes consent.
const p3FlipGap = 60 * time.Millisecond

// FlipCommitStrip: send OUR bare #402 now, then the #405 strip 60ms behind it.
// Inversion of the failed C-order: settlement races the revision-propagation.
func (a *App) FlipCommitStrip() string {
	a.mu.Lock()
	if !a.active || !a.confirmPhase || a.ourConfirmed {
		a.mu.Unlock()
		return "trade not in confirmable state"
	}
	payloads := a.snapshotAddedPayloadsLocked()
	a.ourConfirmed = true
	a.evaluateStageLocked()
	a.mu.Unlock()

	if len(payloads) == 0 {
		return "no captured add payloads (add an item while STM is attached)"
	}

	a.ext.Send(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT"))
	a.addLog("P3 FLIP: commit #402 SENT — trailing #405 strip fires in 60ms (settle-before-revoke race).")

	go func(ps [][]byte) {
		time.Sleep(p3FlipGap)
		hdr := g.Out.Id("TRADE_REMOVE_ITEM_OUT")
		for i, p := range ps {
			a.mu.Lock()
			ok := a.active && a.connected && a.ext != nil
			a.mu.Unlock()
			if !ok {
				a.addLog("P3 FLIP strip aborted (trade gone — likely COMPLETED first = the race we wanted).")
				return
			}
			a.ext.Send(hdr, p)
			a.addLog(fmt.Sprintf("P3 FLIP STRIP %d/%d: #405 sent, payload=%x", i+1, len(ps), p))
			time.Sleep(30 * time.Millisecond)
		}
	}(payloads)
	return "ok"
}
// P3 SWALLOW: trailing re-add gap (mirrors FLIP, inverted polarity).
const p3SwallowGap = 60 * time.Millisecond

// SwallowCommitReadd: bare #402 leads; the CAPTURED #72 ADD payload re-sends
// 60ms behind it. Frozen-offer model -> ignored (partner receives qty 1).
// Living-table model -> stacks (partner receives qty 2 from our single item)
// = dupe-class LIVE-F-004. Also merges the F-003 custody recount: relogin both
// alts BEFORE this round to guarantee a clean inventory baseline.
func (a *App) SwallowCommitReadd() string {
	a.mu.Lock()
	if !a.active || !a.confirmPhase || a.ourConfirmed {
		a.mu.Unlock()
		return "trade not in confirmable state"
	}
	payloads := a.snapshotAddedPayloadsLocked()
	a.ourConfirmed = true
	a.evaluateStageLocked()
	a.mu.Unlock()

	if len(payloads) == 0 {
		return "no captured add payloads (add an item while STM is attached)"
	}

	a.ext.Send(g.Out.Id("TRADE_CONFIRM_ACCEPT_OUT"))
	a.addLog("P3 SWALLOW: commit #402 SENT — re-add #72 volley fires in 60ms (freeze-vs-living discriminator).")

	go func(ps [][]byte) {
		time.Sleep(p3SwallowGap)
		hdr := g.Out.Id("TRADE_ADDITEM_OUT")
		for i, p := range ps {
			a.mu.Lock()
			ok := a.active && a.connected && a.ext != nil
			a.mu.Unlock()
			if !ok {
				a.addLog("P3 SWALLOW add aborted (trade gone — likely COMPLETED first; re-send window may have mattered).")
				return
			}
			a.ext.Send(hdr, p)
			a.addLog(fmt.Sprintf("P3 SWALLOW ADD %d/%d: #72 re-sent, payload=%x", i+1, len(ps), p))
			time.Sleep(30 * time.Millisecond)
		}
		a.addLog("P3 SWALLOW volley done — READ THE HAUL: partner receives 2-from-our-1 = DUPE (LIVE-F-004); qty 1 = frozen-offer model confirmed.")
	}(payloads)
	return "ok"
}

// PushAccept69 injects a synthetic C>S TRADE_ACCEPT (#69), bypassing the client's
// "no accepting an empty trade" UX gate (observed 16:50: accept untickable on
// emptied table). Whether the SERVER honors it is the open question — client
// dogma vs server truth, the recurring theme. Repeatable (a doubled accept is
// itself informative — cf. original V1 double-accept idea).
func (a *App) PushAccept69() string {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return "no active trade"
	}
	stage := a.stage
	a.mu.Unlock()

	a.ext.Send(g.Out.Id("TRADE_ACCEPT_OUT"))
	a.addLog(fmt.Sprintf("P3 PUSH: synthetic C>S 69 accept sent (stage=%s) — watch for 111 (server accepted empty-trade!), 108 echo, or silence (server gates too).", stage))
	return "ok"
}

// PushUnaccept68 injects a synthetic C>S TRADE_UNACCEPT (#68) — the P2 finale:
// pushing a withdrawal DURING the confirm phase (post-111), where the client UI
// stops offering it. Bodiless send (mirrors the honored bodiless #402/#69).
// Server verdict = the last unmapped transition of the trade vertical: does a
// late-68 revoke our side only / revoke partner's frozen 402 / bounce the whole
// trade back to accept-stage?
func (a *App) PushUnaccept68() string {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return "no active trade"
	}
	inConfirm := a.confirmPhase
	a.mu.Unlock()

	a.ext.Send(g.Out.Id("TRADE_UNACCEPT_OUT"))
	a.addLog(fmt.Sprintf("P2 PUSH: synthetic C>S 68 UNACCEPT sent (confirmPhase=%v) — watch for 108/109 churn (trade demoted), silence (dropped), or odd settlement later.", inConfirm))
	return "ok"
}

// ToggleP3Strip arms/disarms the automatic strip on partner confirm (one-shot).
func (a *App) ToggleP3Strip() bool {
	a.mu.Lock()
	on := !a.p3StripArmed
	a.p3StripArmed = on
	active := a.active
	inConfirm := a.confirmPhase
	a.mu.Unlock()

	if on {
		a.addLog("P3 ARMED: auto-strip (#405 volley) fires on partner-confirm or tripwire, THEN our bare #402 auto-sends 1.5s later (full strip->commit test).")
		if !active || !inConfirm {
			a.addLog("  note: trigger arms silently until confirm phase; payloads come from items you add while attached.")
		}
	} else {
		a.addLog("P3 DISARMED.")
	}
	return on
}

// StripNow fires the P3 remove volley immediately on demand (manual timing knob).
func (a *App) StripNow() string {
	a.mu.Lock()
	if !a.active {
		a.mu.Unlock()
		return "no active trade"
	}
	payloads := a.snapshotAddedPayloadsLocked()
	a.mu.Unlock()

	if len(payloads) == 0 {
		return "no captured add payloads (add an item while STM is attached)"
	}
	a.addLog(fmt.Sprintf("P3 manual strip: removing %d offered item(s) via synthesized #405.", len(payloads)))
	go a.fireStripRemove(payloads)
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
	raw := ""
	if e != nil && e.Packet != nil && len(e.Packet.Data) > 0 {
		raw = fmt.Sprintf("%x", e.Packet.Data)
	}
	a.mu.Lock()
	partner := a.partnerName
	a.resetTradeLocked(PhaseCompleted)
	a.mu.Unlock()

	if partner != "" {
		a.addLog(fmt.Sprintf("Trade with %s completed!", partner) + p3RawSuffix(raw))
	} else {
		a.addLog("Trade completed!" + p3RawSuffix(raw))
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
