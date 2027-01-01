package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	g "xabbo.b7c.io/goearth"
)

const (
	marketLogLimit    = 200
	messengerLogLimit = 200
	modAlertLimit     = 100
)

// CurrencyState holds live balances from IN 11, IN 6, IN 1102, IN 1110.
type CurrencyState struct {
	Credits       int    `json:"credits"`
	Habloons      int    `json:"habloons"`
	Stamps        int    `json:"stamps"`
	FishTokens    int    `json:"fishTokens"`
	FarmingTokens int    `json:"farmingTokens"`
	HasData       bool   `json:"hasData"`
	UpdatedAt     string `json:"updatedAt"`
}

// InventoryItem represents one raw item in the user's hand strip.
type InventoryItem struct {
	ItemID    int
	StripID   int
	Kind      string // "Floor" or "Wall"
	ClassName string
	Name      string
	ColorHex  string
}

// InventoryItemGroup groups identical hand items with a real quantity.
type InventoryItemGroup struct {
	Quantity  int    `json:"quantity"`
	Name      string `json:"name"`
	ClassName string `json:"className"`
	Kind      string `json:"kind"`
	ColorHex  string `json:"colorHex"`
	ItemIDs   []int  `json:"itemIds"`
}

// RoomFurniItem represents a floor or wall furniture object in the current room.
type RoomFurniItem struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // "Floor" or "Wall"
	ClassName string `json:"className"`
	Name      string `json:"name"`
	ColorHex  string `json:"colorHex"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Z         string `json:"z"`
	State         string `json:"state"`
	IsDice        bool   `json:"isDice"`
	DiceFace      int    `json:"diceFace"`
	IsMarketStall bool   `json:"isMarketStall"`
	StallSign     string `json:"stallSign,omitempty"`
}

// BannedUser represents a user banned from the current room (IN 943).
type BannedUser struct {
	UserID   int    `json:"userId"`
	Username string `json:"username"`
}

// ModerationState tracks room bans, user watchlist, and live join alerts.
type ModerationState struct {
	BannedUsers []BannedUser `json:"bannedUsers"`
	Watchlist   []string     `json:"watchlist"`
	Alerts      []string     `json:"alerts"`
}

// RoomInfo tracks the currently entered room from IN 54 (FLATINFO).
type RoomInfo struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

// MarketOfferRecord stores one recorded item offer seen inside a Market Stall.
type MarketOfferRecord struct {
	Key              string `json:"key"`
	Timestamp        string `json:"timestamp"`
	RoomID           int    `json:"roomId"`
	RoomName         string `json:"roomName"`
	RoomOwner        string `json:"roomOwner"`
	StallID          int    `json:"stallId"`
	StallName        string `json:"stallName"`
	OfferID          int    `json:"offerId"`
	Stock            int    `json:"stock"`
	Kind             string `json:"kind"` // "Floor" or "Wall"
	ClassName        string `json:"className"`
	Name             string `json:"name"`
	ColorRaw         string `json:"colorRaw"`
	ColorHex         string `json:"colorHex"`
	PriceText        string `json:"priceText"`
	PriceNum         int    `json:"priceNum"`
	IsCoinOffer      bool   `json:"isCoinOffer"`
	OfferCoinValue   int    `json:"offerCoinValue"`
	ExchangeIsCoin   bool   `json:"exchangeIsCoin"`
	ExchangeClass    string `json:"exchangeClass"`
	ExchangeColorRaw string `json:"exchangeColorRaw"`
	ExchangeQty      int    `json:"exchangeQty"`
	ExchangeReqCount int    `json:"exchangeReqCount,omitempty"`
	BobbaValue       int    `json:"bobbaValue"`
	BobbaDiff        int    `json:"bobbaDiff"`
	BobbaDiffPct     int    `json:"bobbaDiffPct"`
	BobbaStatus      string `json:"bobbaStatus"` // "", "checking", "found", "not_found"
	MarketMedian     int    `json:"marketMedian"`
	MarketRoomCount  int    `json:"marketRoomCount"`
	MarketDiff       int    `json:"marketDiff"`
	MarketDiffPct    int    `json:"marketDiffPct"`
	EffectiveCost    int    `json:"effectiveCost"`
}

// FlipStep describes one concrete step in a flip/swap trade plan.
type FlipStep struct {
	Action   string `json:"action"` // "BUY", "SWAP", "SELL", "RESELL", "VALUE"
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	RoomID   int    `json:"roomId"`
	RoomName string `json:"roomName"`
	StallID  int    `json:"stallId,omitempty"`
}

// MarketFlip represents a cross-room arbitrage or swap upgrade opportunity.
type MarketFlip struct {
	Key           string     `json:"key"`
	Archived      bool       `json:"archived"`
	Kind          string     `json:"kind"` // "arbitrage", "chain", "swap"
	ItemName      string     `json:"itemName"`
	ClassName     string     `json:"className"`
	ColorHex      string     `json:"colorHex"`
	ProfitCredits int        `json:"profitCredits"`
	IsGuaranteed  bool       `json:"isGuaranteed"`
	Summary       string     `json:"summary"`
	Steps         []FlipStep `json:"steps"`
	BuyPrice      int        `json:"buyPrice"`
	BuyPriceText  string     `json:"buyPriceText"`
	BuyStock      int        `json:"buyStock"`
	BuyRoomID     int        `json:"buyRoomId"`
	BuyRoomName   string     `json:"buyRoomName"`
	BuyRoomOwner  string     `json:"buyRoomOwner"`
	BuyStallID    int        `json:"buyStallId,omitempty"`
	BuyStallName  string     `json:"buyStallName"`
	SellPrice     int        `json:"sellPrice"`
	SellPriceText string     `json:"sellPriceText"`
	SellStock     int        `json:"sellStock"`
	SellRoomID    int        `json:"sellRoomId"`
	SellRoomName  string     `json:"sellRoomName"`
	SellRoomOwner string     `json:"sellRoomOwner"`
	SellStallID   int        `json:"sellStallId,omitempty"`
	SellStallName string     `json:"sellStallName"`
}

// DerbyRow is one leaderboard row from IN 1121.
type DerbyRow struct {
	Position   int    `json:"position"`
	Name       string `json:"name"`
	ScoreText  string `json:"scoreText"`
	FishCaught int    `json:"fishCaught"`
	GoldenFish int    `json:"goldenFish"`
}

// ActivityState tracks Fishing, Derby, and Gardening status (IN 1101-1122).
type ActivityState struct {
	RodLevel      int        `json:"rodLevel"`
	FarmingLevel  int        `json:"farmingLevel"`
	DerbyTimer    string     `json:"derbyTimer"`
	DerbyMode     string     `json:"derbyMode"`
	DerbyRows     []DerbyRow `json:"derbyRows"`
	RecentEvents  []string   `json:"recentEvents"`
	LastUpdatedAt string     `json:"lastUpdatedAt"`
}

// DailyTaskItem represents one daily task from IN 1200.
type DailyTaskItem struct {
	TaskID          int    `json:"taskId"`
	Code            string `json:"code"`
	QuestType       string `json:"questType"`
	Repeats         int    `json:"repeats"`
	RequiredRepeats int    `json:"requiredRepeats"`
	Status          int    `json:"status"`
	SecondsLeft     int    `json:"secondsLeft"`
}

// TasksState holds daily tasks and reward track updates.
type TasksState struct {
	DailyTasks   []DailyTaskItem `json:"dailyTasks"`
	RewardEvents []string        `json:"rewardEvents"`
	UpdatedAt    string          `json:"updatedAt"`
}

// MessengerEntry records an incoming console/friends-chat message or friend event.
type MessengerEntry struct {
	Timestamp string `json:"timestamp"`
	Kind      string `json:"kind"` // "message", "request", "friend"
	Sender    string `json:"sender"`
	SenderID  int    `json:"senderId"`
	Text      string `json:"text"`
}

// SuiteState is the combined snapshot for all extended tabs in the All-in-One Tool.
type SuiteState struct {
	CurrentRoom RoomInfo             `json:"currentRoom"`
	Currencies  CurrencyState        `json:"currencies"`
	Inventory   []InventoryItemGroup `json:"inventory"`
	InvTotal    int                  `json:"invTotal"`
	RoomFurni   []RoomFurniItem      `json:"roomFurni"`
	DiceCount   int                  `json:"diceCount"`
	Moderation  ModerationState      `json:"moderation"`
	Market         []MarketOfferRecord `json:"market"`
	MarketFlips    []MarketFlip        `json:"marketFlips"`
	RoomStallCount int                 `json:"roomStallCount"`
	AutoScanStalls bool                `json:"autoScanStalls"`
	ScanningStalls  bool                `json:"scanningStalls"`
	ScanStatusText  string              `json:"scanStatusText"`
	BobbaCached        int                 `json:"bobbaCached"`
	BobbaNotFound      int                 `json:"bobbaNotFound"`
	BobbaUnchecked     int                 `json:"bobbaUnchecked"`
	LastAutoRemovedMsg string              `json:"lastAutoRemovedMsg"`
	LastAutoRemovedSeq uint64              `json:"lastAutoRemovedSeq"`
	Messenger          []MessengerEntry    `json:"messenger"`
}

func (a *App) registerSuiteHeaders() {
	if a.ext == nil {
		return
	}
	h := a.ext.Headers()
	h.Add("PW_GET_CREDITS", g.Header{Dir: g.Out, Value: 8})
	h.Add("PW_GET_CORE_BALANCES", g.Header{Dir: g.Out, Value: 11})
	h.Add("PW_TRYFLAT", g.Header{Dir: g.Out, Value: 57})
	h.Add("PW_GOTOFLAT", g.Header{Dir: g.Out, Value: 59})
	h.Add("PW_GETSTRIP", g.Header{Dir: g.Out, Value: 65})
	h.Add("PW_TRADE_ADDITEM", g.Header{Dir: g.Out, Value: 72})
	h.Add("PW_TRADE_REMOVE_ITEM", g.Header{Dir: g.Out, Value: 405})
	h.Add("PW_SETSTUFFDATA", g.Header{Dir: g.Out, Value: 74})
	h.Add("PW_THROW_DICE", g.Header{Dir: g.Out, Value: 76})
	h.Add("PW_DICE_OFF", g.Header{Dir: g.Out, Value: 77})
	h.Add("PW_KICKPLAYER", g.Header{Dir: g.Out, Value: 168})
	h.Add("PW_ROOMBAN", g.Header{Dir: g.Out, Value: 330})
	h.Add("PW_GET_BANNED_ROOM_USERS", g.Header{Dir: g.Out, Value: 3293})
	h.Add("PW_UNBAN_ROOM_USER", g.Header{Dir: g.Out, Value: 3294})
	h.Add("PW_GET_FISH_TOKENS", g.Header{Dir: g.Out, Value: 1102})
	h.Add("PW_GET_FISHING_ROD_LEVEL", g.Header{Dir: g.Out, Value: 1105})
	h.Add("PW_GET_FARMING_TOKENS", g.Header{Dir: g.Out, Value: 1110})
	h.Add("PW_GET_FARMING_LEVEL", g.Header{Dir: g.Out, Value: 1112})
	h.Add("PW_GET_DERBY_LEADERBOARD", g.Header{Dir: g.Out, Value: 1121})
	h.Add("PW_GET_DAILY_TASKS", g.Header{Dir: g.Out, Value: 1200})
	h.Add("PW_CLAIM_DAILY_TASK", g.Header{Dir: g.Out, Value: 1201})
	h.Add("PW_MARKET_STALL_OPEN", g.Header{Dir: g.Out, Value: 3410})
	h.Add("PW_MARKET_STALL_CLOSE", g.Header{Dir: g.Out, Value: 3411})
}

func (a *App) observeSuitePacket(dir g.Direction, header uint16, data []byte, at time.Time) {
	if dir != g.In {
		return
	}
	ts := at.Format("15:04:05")

	switch header {
	// --- Currencies ---
	case 6: // PURSE (credits text)
		raw := strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(data), ""), "\x02"))
		raw = strings.Split(raw, ".")[0]
		if v, err := strconv.Atoi(raw); err == nil {
			a.mu.Lock()
			a.currencies.Credits = v
			a.currencies.HasData = true
			a.currencies.UpdatedAt = ts
			a.mu.Unlock()
		}

	case 11: // CORE_CURRENCY_BALANCES (5 VL64s: credits, habloons, stamps, fish, farming)
		c, p1, ok1 := readVL64(data, 0)
		h, p2, ok2 := readVL64(data, p1)
		s, p3, ok3 := readVL64(data, p2)
		fi, p4, ok4 := readVL64(data, p3)
		fa, _, ok5 := readVL64(data, p4)
		if ok1 && ok2 && ok3 && ok4 && ok5 {
			a.mu.Lock()
			a.currencies = CurrencyState{
				Credits:       c,
				Habloons:      h,
				Stamps:        s,
				FishTokens:    fi,
				FarmingTokens: fa,
				HasData:       true,
				UpdatedAt:     ts,
			}
			a.mu.Unlock()
		}

	case 1102: // FISH_TOKENS
		if v, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			a.currencies.FishTokens = v
			a.currencies.HasData = true
			a.currencies.UpdatedAt = ts
			a.mu.Unlock()
		}

	case 1110: // FARMING_TOKENS
		if v, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			a.currencies.FarmingTokens = v
			a.currencies.HasData = true
			a.currencies.UpdatedAt = ts
			a.mu.Unlock()
		}

	// --- Inventory / Hand ---
	case 98, 140: // STRIPINFO
		items := parseStripInfoItems(data)
		if len(items) > 0 {
			a.mu.Lock()
			for _, it := range items {
				a.inventory[it.ItemID] = it
			}
			a.mu.Unlock()
		}

	case 99: // REMOVESTRIPITEM
		if id, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			delete(a.inventory, id)
			a.mu.Unlock()
		} else if id, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
			a.mu.Lock()
			delete(a.inventory, id)
			a.mu.Unlock()
		}

	// --- Room Furni & Dice ---
	case 18, 33: // CLC (room closed) / ROOM_READY
		a.mu.Lock()
		a.roomFurni = make(map[string]RoomFurniItem)
		a.scanGen++
		a.scanningStalls = false
		a.scanStatusText = ""
		a.silentScanStalls = make(map[int]bool)
		a.mu.Unlock()

	case 32: // ACTIVE_OBJECTS (full floor furni list for current room — replaces previous room's floor items)
		items := parseActiveObjectsList(data)
		hasStalls := false
		a.mu.Lock()
		// Cancel any scan from a previous room and clear previous floor furni.
		a.scanGen++
		a.scanningStalls = false
		a.scanStatusText = ""
		a.silentScanStalls = make(map[int]bool)
		for k, f := range a.roomFurni {
			if f.Kind == "Floor" {
				delete(a.roomFurni, k)
			}
		}
		for _, it := range items {
			a.roomFurni[it.ID] = it
			a.recordFurniCatalogLocked(it)
			if it.IsMarketStall {
				hasStalls = true
			}
		}
		autoScan := a.autoScanStalls && !a.tourRunning
		myGen := a.scanGen
		a.lastGoRoomID = 0
		openStallID := 0
		if a.pendingOpenStallID > 0 && (a.pendingOpenRoomID == 0 || a.currentRoom.ID == a.pendingOpenRoomID) {
			openStallID = a.pendingOpenStallID
			a.pendingOpenStallID = 0
			a.pendingOpenRoomID = 0
			delete(a.silentScanStalls, openStallID)
		}
		shouldFindStall := a.pendingFindStallClass != "" && a.pendingFindStallRoomID > 0 && a.currentRoom.ID == a.pendingFindStallRoomID
		pendingLookupKind := ""
		pendingLookupID := ""
		if a.pendingStallLookupClass != "" && a.pendingStallLookupRoomID > 0 && a.currentRoom.ID == a.pendingStallLookupRoomID {
			wantCls := a.pendingStallLookupClass
			for _, it := range a.roomFurni {
				if !it.IsMarketStall && strings.ToLower(strings.TrimSpace(it.ClassName)) == wantCls {
					pendingLookupKind = it.Kind
					pendingLookupID = sanitizeFurniObjectID(it.ID)
					break
				}
			}
			if pendingLookupID != "" {
				a.pendingStallLookupRoomID = 0
				a.pendingStallLookupClass = ""
				a.pendingStallLookupKind = ""
				a.pendingStallLookupObjID = ""
			} else if !strings.EqualFold(a.pendingStallLookupKind, "wall") {
				// Floor item not found in this room (e.g. picked up); fall back to saved ID.
				pendingLookupKind = a.pendingStallLookupKind
				pendingLookupID = a.pendingStallLookupObjID
				a.pendingStallLookupRoomID = 0
				a.pendingStallLookupClass = ""
				a.pendingStallLookupKind = ""
				a.pendingStallLookupObjID = ""
			}
		}
		a.mu.Unlock()

		if pendingLookupID != "" && a.ext != nil {
			go func(k, id string) {
				time.Sleep(350 * time.Millisecond)
				_ = a.QueryFurniStalls(k, id)
			}(pendingLookupKind, pendingLookupID)
		}

		if openStallID > 0 && a.ext != nil {
			go func(sid int) {
				time.Sleep(350 * time.Millisecond)
				if a.ext != nil {
					a.ext.Send(g.Out.Id("PW_MARKET_STALL_OPEN"), encodeVL64Payload(sid))
				}
			}(openStallID)
		} else if shouldFindStall && hasStalls && a.ext != nil {
			go func() {
				time.Sleep(500 * time.Millisecond)
				a.mu.RLock()
				stillWanted := a.scanGen == myGen && a.pendingFindStallClass != "" && a.currentRoom.ID == a.pendingFindStallRoomID
				a.mu.RUnlock()
				if stillWanted {
					_ = a.ScanRoomStalls()
				}
			}()
		} else if hasStalls && autoScan && a.ext != nil {
			go func() {
				time.Sleep(600 * time.Millisecond)
				a.mu.RLock()
				stillCurrent := a.scanGen == myGen && a.autoScanStalls
				a.mu.RUnlock()
				if stillCurrent {
					_ = a.ScanRoomStalls()
				}
			}()
		}

	case 93, 95: // ACTIVEOBJECT_ADD / ACTIVEOBJECT_UPDATE
		if it, _, ok := parseSingleActiveObject(data, 0); ok {
			a.mu.Lock()
			a.roomFurni[it.ID] = it
			a.recordFurniCatalogLocked(it)
			a.mu.Unlock()
		}

	case 94: // ACTIVEOBJECT_REMOVE
		idStr, _, ok := readShockwaveInString(data, 0)
		if !ok {
			idStr = strings.TrimSpace(strings.TrimSuffix(string(data), "\x02"))
		}
		if idStr != "" {
			a.mu.Lock()
			delete(a.roomFurni, idStr)
			a.mu.Unlock()
		}

	case 45: // ITEMS (wall items)
		raw := strings.ToValidUTF8(string(data), "")
		a.mu.Lock()
		for _, line := range strings.Split(raw, "\r") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\x02"))
			cols := strings.Split(line, "\t")
			if len(cols) >= 5 {
				cleanID := sanitizeFurniObjectID(cols[0])
				if cleanID == "" {
					continue
				}
				wItem := RoomFurniItem{
					ID:        cleanID,
					Kind:      "Wall",
					ClassName: cols[1],
					Name:      formatFurniClassName(cols[1]),
					State:     cols[4],
				}
				a.roomFurni["w:"+cleanID] = wItem
				a.recordFurniCatalogLocked(wItem)
			}
		}
		pendingLookupKind := ""
		pendingLookupID := ""
		if a.pendingStallLookupClass != "" && a.pendingStallLookupRoomID > 0 && a.currentRoom.ID == a.pendingStallLookupRoomID {
			wantCls := a.pendingStallLookupClass
			for _, it := range a.roomFurni {
				if !it.IsMarketStall && strings.ToLower(strings.TrimSpace(it.ClassName)) == wantCls {
					pendingLookupKind = it.Kind
					pendingLookupID = sanitizeFurniObjectID(it.ID)
					break
				}
			}
			if pendingLookupID == "" {
				pendingLookupKind = a.pendingStallLookupKind
				pendingLookupID = a.pendingStallLookupObjID
			}
			a.pendingStallLookupRoomID = 0
			a.pendingStallLookupClass = ""
			a.pendingStallLookupKind = ""
			a.pendingStallLookupObjID = ""
		}
		a.mu.Unlock()
		if pendingLookupID != "" && a.ext != nil {
			go func(k, id string) {
				time.Sleep(350 * time.Millisecond)
				_ = a.QueryFurniStalls(k, id)
			}(pendingLookupKind, pendingLookupID)
		}

	case 88: // STUFFDATAUPDATE
		if idStr, p1, ok := readShockwaveInString(data, 0); ok {
			stateStr, _, ok2 := readShockwaveInString(data, p1)
			if !ok2 {
				stateStr = strings.TrimSpace(strings.ToValidUTF8(string(data[p1:]), ""))
			}
			a.mu.Lock()
			if it, exists := a.roomFurni[idStr]; exists {
				it.State = stateStr
				a.roomFurni[idStr] = it
			}
			a.mu.Unlock()
		}

	case 90: // DICE_VALUE
		raw := strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(data), ""), "\x02"))
		parts := strings.Fields(raw)
		if len(parts) == 2 {
			diceID, err1 := strconv.Atoi(parts[0])
			rawVal, err2 := strconv.Atoi(parts[1])
			if err1 == nil && err2 == nil {
				face := rawVal - diceID*38
				a.mu.Lock()
				idStr := strconv.Itoa(diceID)
				it, exists := a.roomFurni[idStr]
				if !exists {
					it = RoomFurniItem{ID: idStr, Kind: "Floor", ClassName: "edice", Name: "Dice #" + idStr, IsDice: true}
				}
				it.IsDice = true
				if face >= 0 && face <= 6 {
					it.DiceFace = face
					it.State = strconv.Itoa(face)
				}
				a.roomFurni[idStr] = it
				a.mu.Unlock()
			}
		}

	// --- Moderation ---
	case 943: // USERS_BANNED_FROM_ROOM
		cnt, pos, ok := readVL64(data, 0)
		if ok && cnt >= 0 && cnt <= 500 {
			banned := make([]BannedUser, 0, cnt)
			for i := 0; i < cnt; i++ {
				uid, p1, ok1 := readVL64(data, pos)
				uname, p2, ok2 := readShockwaveInString(data, p1)
				if !ok1 || !ok2 {
					break
				}
				banned = append(banned, BannedUser{UserID: uid, Username: uname})
				pos = p2
			}
			a.mu.Lock()
			a.bannedUsers = banned
			a.mu.Unlock()
		}

	case 35, 3898: // USER_BANNED / HOBBA_ROOM_BAN
		msg := strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(data), ""), "\x02"))
		a.mu.Lock()
		a.appendModAlertLocked(fmt.Sprintf("[%s] Room ban event: %s", ts, msg))
		a.mu.Unlock()

	// --- Room Info (FLATINFO 54) ---
	case 54: // FLATINFO: ableMove(vl64), door(vl64), flatId(vl64), owner(str), marker(str), name(str), desc(str)
		if _, p1, ok1 := readVL64(data, 0); ok1 {
			if _, p2, ok2 := readVL64(data, p1); ok2 {
				if flatID, p3, ok3 := readVL64(data, p2); ok3 {
					if owner, p4, ok4 := readShockwaveInString(data, p3); ok4 {
						if _, p5, ok5 := readShockwaveInString(data, p4); ok5 { // marker
							if rname, _, ok6 := readShockwaveInString(data, p5); ok6 {
								a.mu.Lock()
								// Ignore FLATINFO replies triggered by background Room ID Range probing
								// so we don't clobber the user's actual currentRoom.
								isProbe := a.isProbedFlatLocked(flatID) && flatID != a.pendingGotoRoomID && flatID != a.lastGoRoomID
								if !isProbe {
									if a.currentRoom.ID != 0 && a.currentRoom.ID != flatID {
										a.scanGen++
										a.scanningStalls = false
										a.scanStatusText = ""
										a.silentScanStalls = make(map[int]bool)
									}
									a.currentRoom = RoomInfo{
										ID:    flatID,
										Name:  strings.TrimSpace(rname),
										Owner: strings.TrimSpace(owner),
									}
								}
								a.mu.Unlock()
							}
						}
					}
				}
			}
		}

	case 41: // FLAT_LETIN — server approved TRYFLAT; now send GOTOFLAT immediately
		a.mu.Lock()
		rid := a.pendingGotoRoomID
		a.pendingGotoRoomID = 0
		a.mu.Unlock()
		if rid > 0 && a.ext != nil {
			a.ext.Send(g.Out.Id("PW_GOTOFLAT"), []byte(strconv.Itoa(rid)))
		}

	case 131, 224, 91: // FLATNOTALLOWEDTOENTER, CANTCONNECT, DOORBELL_RINGING
		reason := "closed/locked"
		if header == 91 {
			reason = "doorbell locked"
		} else if header == 224 {
			reason = "full or unavailable"
		}
		a.mu.Lock()
		targetRoomID := 0
		if !a.tourRunning && a.lastGoRoomID > 0 && time.Since(a.lastGoRoomAt) <= 10*time.Second {
			targetRoomID = a.lastGoRoomID
			a.lastGoRoomID = 0
			a.pendingGotoRoomID = 0
			a.pendingOpenRoomID = 0
			a.pendingOpenStallID = 0
		}
		a.mu.Unlock()
		if targetRoomID > 0 {
			removed, roomName := a.removeRoomFromMarketInternal(targetRoomID, "Closed / Locked")
			a.mu.Lock()
			a.lastAutoRemovedSeq++
			if roomName == "" {
				roomName = fmt.Sprintf("Room #%d", targetRoomID)
			}
			if removed > 0 {
				a.lastAutoRemovedMsg = fmt.Sprintf("%s is %s — removed %d offer(s) from Market & Flips", roomName, reason, removed)
			} else {
				a.lastAutoRemovedMsg = fmt.Sprintf("%s is %s — marked closed", roomName, reason)
			}
			a.mu.Unlock()
		}

	// --- Marketplace & Stalls ---
	case 1307: // ORIGINS_FURNI_STALLS (handle_origins_furni_stalls)
		a.handleOriginsFurniStalls1307(data, ts)

	case 1260: // OPEN_MARKET: stallId, isOwner, slotCount, upgradeCost, signText, offerCount, offers...
		stallID, signText, offers, ok := parseOpenMarket1260(data)
		if ok {
			a.mu.Lock()
			room := a.currentRoom
			a.lastMarketStallID = stallID
			a.lastMarketStallName = signText
			// Remove older entries from this exact stall in this room so stock/removals stay accurate
			if room.ID > 0 || stallID > 0 {
				kept := a.marketRecords[:0]
				for _, r := range a.marketRecords {
					if r.RoomID == room.ID && r.StallID == stallID {
						continue
					}
					kept = append(kept, r)
				}
				a.marketRecords = kept
			}
			matchedStallID := 0
			for _, o := range offers {
				o.Timestamp = ts
				o.RoomID = room.ID
				o.RoomName = room.Name
				o.RoomOwner = room.Owner
				o.StallID = stallID
				o.StallName = signText
				o.Key = fmt.Sprintf("%d:%d:%d", room.ID, stallID, o.OfferID)
				a.upsertMarketRecordLocked(o)
				if matchedStallID == 0 && stallID > 0 && o.Stock > 0 &&
					a.pendingFindStallClass != "" && room.ID == a.pendingFindStallRoomID &&
					strings.EqualFold(strings.TrimSpace(o.ClassName), a.pendingFindStallClass) {
					matchedStallID = stallID
				}
			}
			if matchedStallID > 0 {
				a.pendingFindStallClass = ""
				a.pendingFindStallRoomID = 0
				a.scanGen++
				a.scanningStalls = false
				a.scanStatusText = ""
				delete(a.silentScanStalls, matchedStallID)
			}
			a.mu.Unlock()
			a.saveMarketRecordsAsync()
			if matchedStallID > 0 && a.ext != nil {
				go func(sid int) {
					time.Sleep(150 * time.Millisecond)
					if a.ext != nil {
						a.ext.Send(g.Out.Id("PW_MARKET_STALL_OPEN"), encodeVL64Payload(sid))
					}
				}(matchedStallID)
			}
		}

	case 1261: // MARKET_UPSERT_OFFER: single parse_market_offer
		if rec, _, ok := parseSingleMarketOffer(data, 0); ok {
			a.mu.Lock()
			room := a.currentRoom
			rec.Timestamp = ts
			rec.RoomID = room.ID
			rec.RoomName = room.Name
			rec.RoomOwner = room.Owner
			rec.StallID = a.lastMarketStallID
			rec.StallName = a.lastMarketStallName
			rec.Key = fmt.Sprintf("%d:%d:%d", room.ID, rec.StallID, rec.OfferID)
			a.upsertMarketRecordLocked(rec)
			a.mu.Unlock()
		}

	case 1262: // MARKET_REMOVE_OFFER (offerId)
		if offerID, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			kept := a.marketRecords[:0]
			for _, r := range a.marketRecords {
				if r.RoomID == a.currentRoom.ID && r.StallID == a.lastMarketStallID && r.OfferID == offerID {
					continue
				}
				kept = append(kept, r)
			}
			a.marketRecords = kept
			a.mu.Unlock()
		}

	case 1263: // MARKET_UPDATE_STOCK (offerId, stock)
		if offerID, p1, ok1 := readVL64(data, 0); ok1 {
			if stock, _, ok2 := readVL64(data, p1); ok2 {
				a.mu.Lock()
				for i := range a.marketRecords {
					if a.marketRecords[i].RoomID == a.currentRoom.ID && a.marketRecords[i].StallID == a.lastMarketStallID && a.marketRecords[i].OfferID == offerID {
						a.marketRecords[i].Stock = stock
						a.marketRecords[i].Timestamp = ts
					}
				}
				a.mu.Unlock()
			}
		}

	// --- Fishing, Derby & Gardening ---
	case 1105: // FISHING_ROD_LEVEL
		if v, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			a.activity.RodLevel = v
			a.activity.LastUpdatedAt = ts
			a.mu.Unlock()
		}

	case 1112: // FARMING_LEVEL
		if v, _, ok := readVL64(data, 0); ok {
			a.mu.Lock()
			a.activity.FarmingLevel = v
			a.activity.LastUpdatedAt = ts
			a.mu.Unlock()
		}

	case 1122: // DERBY_TIMER_UPDATE
		timerStr, _, ok := readShockwaveInString(data, 0)
		if !ok {
			timerStr = strings.TrimSpace(strings.ToValidUTF8(string(data), ""))
		}
		a.mu.Lock()
		a.activity.DerbyTimer = timerStr
		a.activity.LastUpdatedAt = ts
		a.mu.Unlock()

	case 1121: // DERBY_LEADERBOARD
		if mode, p1, ok := readShockwaveInString(data, 0); ok {
			_, p2, ok2 := readVL64(data, p1) // page
			_, p3, ok3 := readVL64(data, p2) // totalPages
			cnt, pos, ok4 := readVL64(data, p3)
			if ok2 && ok3 && ok4 && cnt >= 0 && cnt <= 200 {
				rows := make([]DerbyRow, 0, cnt)
				for i := 0; i < cnt; i++ {
					rpos, q1, b1 := readVL64(data, pos)
					rname, q2, b2 := readShockwaveInString(data, q1)
					rscore, q3, b3 := readShockwaveInString(data, q2)
					rfish, q4, b4 := readVL64(data, q3)
					rgold, q5, b5 := readVL64(data, q4)
					if !b1 || !b2 || !b3 || !b4 || !b5 {
						break
					}
					rows = append(rows, DerbyRow{
						Position:   rpos,
						Name:       rname,
						ScoreText:  rscore,
						FishCaught: rfish,
						GoldenFish: rgold,
					})
					pos = q5
				}
				a.mu.Lock()
				a.activity.DerbyMode = mode
				a.activity.DerbyRows = rows
				a.activity.LastUpdatedAt = ts
				a.mu.Unlock()
			}
		}

	case 1106, 1108, 1111, 1115, 1116, 1117, 1118, 1119, 1120:
		name := resolvePacketName("in", header, "")
		a.mu.Lock()
		a.activity.RecentEvents = append(a.activity.RecentEvents, fmt.Sprintf("[%s] %s: %s", ts, name, makePreview(data)))
		if len(a.activity.RecentEvents) > 80 {
			a.activity.RecentEvents = a.activity.RecentEvents[len(a.activity.RecentEvents)-80:]
		}
		a.activity.LastUpdatedAt = ts
		a.mu.Unlock()

	// --- Daily Tasks & Reward Tracks ---
	case 1200: // HANDLEDAILYTASKS
		if tasks := parseDailyTasks(data); len(tasks) > 0 {
			a.mu.Lock()
			a.tasks.DailyTasks = tasks
			a.tasks.UpdatedAt = ts
			a.mu.Unlock()
		}

	case 1201, 3642, 3643, 3644, 3645:
		name := resolvePacketName("in", header, "")
		a.mu.Lock()
		a.tasks.RewardEvents = append(a.tasks.RewardEvents, fmt.Sprintf("[%s] %s: %s", ts, name, makePreview(data)))
		if len(a.tasks.RewardEvents) > 80 {
			a.tasks.RewardEvents = a.tasks.RewardEvents[len(a.tasks.RewardEvents)-80:]
		}
		a.tasks.UpdatedAt = ts
		a.mu.Unlock()

	// --- Messenger & Friends ---
	case 134: // MESSENGER_MESSAGE (msgId str, senderID vl64, time str, message str)
		if _, p1, ok1 := readShockwaveInString(data, 0); ok1 {
			if sid, p2, ok2 := readVL64(data, p1); ok2 {
				if mtime, p3, ok3 := readShockwaveInString(data, p2); ok3 {
					if mtext, _, ok4 := readShockwaveInString(data, p3); ok4 {
						a.mu.Lock()
						sender := a.resolveTraderNameLocked(sid)
						if mtime != "" {
							ts = mtime
						}
						a.appendMessengerLocked(MessengerEntry{
							Timestamp: ts,
							Kind:      "message",
							Sender:    sender,
							SenderID:  sid,
							Text:      mtext,
						})
						a.mu.Unlock()
					}
				}
			}
		}

	case 132: // BUDDY_REQUEST
		a.mu.Lock()
		a.appendMessengerLocked(MessengerEntry{
			Timestamp: ts,
			Kind:      "request",
			Sender:    "Friend Request",
			Text:      makePreview(data),
		})
		a.mu.Unlock()

	case 137, 138: // ADD_BUDDY / REMOVE_BUDDY
		name := resolvePacketName("in", header, "")
		a.mu.Lock()
		a.appendMessengerLocked(MessengerEntry{
			Timestamp: ts,
			Kind:      "friend",
			Sender:    name,
			Text:      makePreview(data),
		})
		a.mu.Unlock()
	}
}

func (a *App) checkWatchlistOnUsersLocked(users []RoomUser, ts string) {
	if len(a.watchlist) == 0 {
		return
	}
	watchSet := make(map[string]bool, len(a.watchlist))
	for _, w := range a.watchlist {
		watchSet[strings.ToLower(strings.TrimSpace(w))] = true
	}
	for _, u := range users {
		if watchSet[strings.ToLower(u.Username)] {
			a.appendModAlertLocked(fmt.Sprintf("[%s] WATCHLIST MATCH: %s entered room (ChatID %d, TradeID %d)", ts, u.Username, u.ChatID, u.TradeID))
		}
	}
}

func (a *App) appendModAlertLocked(msg string) {
	a.modAlerts = append(a.modAlerts, msg)
	if len(a.modAlerts) > modAlertLimit {
		a.modAlerts = a.modAlerts[len(a.modAlerts)-modAlertLimit:]
	}
}

func (a *App) appendMessengerLocked(entry MessengerEntry) {
	a.messengerLog = append(a.messengerLog, entry)
	if len(a.messengerLog) > messengerLogLimit {
		a.messengerLog = a.messengerLog[len(a.messengerLog)-messengerLogLimit:]
	}
}

// --- Parsers for StripInfo, ActiveObjects, DailyTasks ---

func parseStripInfoItems(data []byte) []InventoryItem {
	// 1. Keystone binary STRIPINFO (140):
	// count(vl64), then per stacked slot:
	//   mainID(vl64), extraCount(vl64), extraIDs[extraCount](vl64),
	//   objectPos(vl64), striptype(str "S"/"I"), templateID(vl64), shortStay(vl64), accountBound(vl64),
	//   class(str),
	//   if "S": dimX(vl64), dimY(vl64), colors(str)
	//   if "I": props(str)
	if cnt, pos, ok := readVL64(data, 0); ok && cnt > 0 && cnt <= 2000 {
		items := make([]InventoryItem, 0, cnt)
		okAll := true
		for i := 0; i < cnt; i++ {
			mainID, p1, b1 := readVL64(data, pos)
			if !b1 {
				okAll = false
				break
			}
			extraCnt, pCur, b2 := readVL64(data, p1)
			if !b2 || extraCnt < 0 || extraCnt > 5000 {
				okAll = false
				break
			}
			ids := make([]int, 0, 1+extraCnt)
			ids = append(ids, mainID)
			for j := 0; j < extraCnt; j++ {
				var eid int
				if eid, pCur, ok = readVL64(data, pCur); !ok {
					okAll = false
					break
				}
				ids = append(ids, eid)
			}
			if !okAll {
				break
			}
			if _, pCur, ok = readVL64(data, pCur); !ok { // objectPos
				okAll = false
				break
			}
			striptype, p3, b3 := readShockwaveInString(data, pCur)
			_, p4, b4 := readVL64(data, p3) // templateId
			_, p5, b5 := readVL64(data, p4) // shortStay
			_, p6, b6 := readVL64(data, p5) // accountBound
			cls, p7, b7 := readShockwaveInString(data, p6)
			if !b3 || !b4 || !b5 || !b6 || !b7 {
				okAll = false
				break
			}
			pos = p7
			kind := "Wall"
			colors := ""
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(striptype)), "S") {
				kind = "Floor"
				if _, pos, ok = readVL64(data, pos); !ok { // dimX
					okAll = false
					break
				}
				if _, pos, ok = readVL64(data, pos); !ok { // dimY
					okAll = false
					break
				}
				if colors, pos, ok = readShockwaveInString(data, pos); !ok { // colors
					okAll = false
					break
				}
			} else {
				if _, pos, ok = readShockwaveInString(data, pos); !ok { // wall props
					okAll = false
					break
				}
			}
			displayName := formatFurniClassName(cls)
			colorHex := primaryFurniColor(colors)
			for _, id := range ids {
				items = append(items, InventoryItem{
					ItemID:    id,
					StripID:   mainID,
					Kind:      kind,
					ClassName: cls,
					Name:      displayName,
					ColorHex:  colorHex,
				})
			}
		}
		if okAll && len(items) > 0 {
			return items
		}
	}

	// 2. Fallback: classic Shockwave text STRIPINFO (SO/SI records separated by \r or \x1e)
	raw := strings.ToValidUTF8(string(data), "")
	var items []InventoryItem
	for _, rec := range strings.Split(raw, "\r") {
		cols := strings.Split(strings.TrimSpace(rec), "\x1e")
		if len(cols) < 5 {
			cols = strings.Split(strings.TrimSpace(rec), "\t")
		}
		if len(cols) >= 5 {
			id, err := strconv.Atoi(cols[0])
			if err != nil {
				continue
			}
			kind := "Wall"
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(cols[2])), "S") {
				kind = "Floor"
			}
			cls := cols[4]
			colors := ""
			if len(cols) >= 8 {
				colors = cols[7]
			}
			items = append(items, InventoryItem{
				ItemID:    id,
				Kind:      kind,
				ClassName: cls,
				Name:      formatFurniClassName(cls),
				ColorHex:  primaryFurniColor(colors),
			})
		}
	}
	return items
}

func parseActiveObjectsList(data []byte) []RoomFurniItem {
	cnt, pos, ok := readVL64(data, 0)
	if !ok || cnt <= 0 || cnt > 2000 {
		return nil
	}
	items := make([]RoomFurniItem, 0, cnt)
	for i := 0; i < cnt; i++ {
		it, next, ok := parseSingleActiveObject(data, pos)
		if !ok {
			break
		}
		items = append(items, it)
		pos = next
	}
	return items
}

// parseSingleActiveObject parses one Habbo Origins Keystone ACTIVE_OBJECTS(32)
// entry matching hh_room/Room Handler Class::parseActiveObject in scripts.bin.
func parseSingleActiveObject(data []byte, pos int) (RoomFurniItem, int, bool) {
	if it, next, ok := parseSingleActiveObjectKeystone(data, pos); ok {
		return it, next, true
	}
	return parseSingleActiveObjectLegacy(data, pos)
}

func parseSingleActiveObjectKeystone(data []byte, pos int) (RoomFurniItem, int, bool) {
	idStr, p1, ok := readShockwaveInString(data, pos)
	if !ok || idStr == "" {
		return RoomFurniItem{}, pos, false
	}
	// ownerID (VL64)
	_, p2, ok := readVL64(data, p1)
	if !ok {
		return RoomFurniItem{}, pos, false
	}
	cls, p3, ok := readShockwaveInString(data, p2)
	if !ok || cls == "" {
		return RoomFurniItem{}, pos, false
	}
	x, p4, ok1 := readVL64(data, p3)
	y, p5, ok2 := readVL64(data, p4)
	_, p6, ok3 := readVL64(data, p5) // dimX
	_, p7, ok4 := readVL64(data, p6) // dimY
	_, p8, ok5 := readVL64(data, p7) // direction
	z, p9, ok6 := readShockwaveInString(data, p8)
	colors, p10, ok7 := readShockwaveInString(data, p9)
	_, p11, ok8 := readShockwaveInString(data, p10) // runtimeData
	_, p12, ok9 := readVL64(data, p11)              // extra
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || !ok8 || !ok9 {
		return RoomFurniItem{}, pos, false
	}

	// walkingSurfaceCandidate (VL64) + walkingSurfaceTiles (count + x, y, altStr)
	_, p13, ok := readVL64(data, p12)
	if !ok {
		return RoomFurniItem{}, pos, false
	}
	tileCount, pCur, ok := readVL64(data, p13)
	if !ok || tileCount < 0 || tileCount > 100 {
		return RoomFurniItem{}, pos, false
	}
	for t := 0; t < tileCount; t++ {
		if _, pCur, ok = readVL64(data, pCur); !ok { // tileX
			return RoomFurniItem{}, pos, false
		}
		if _, pCur, ok = readVL64(data, pCur); !ok { // tileY
			return RoomFurniItem{}, pos, false
		}
		if _, pCur, ok = readShockwaveInString(data, pCur); !ok { // tileAltitude
			return RoomFurniItem{}, pos, false
		}
	}

	// stuffdata (string)
	stuffData, pCur, ok := readShockwaveInString(data, pCur)
	if !ok {
		return RoomFurniItem{}, pos, false
	}

	// propsType (VL64): 0=none, 1=plantProps, 2=stallProps, 3=cookingProps
	propsType, pCur, ok := readVL64(data, pCur)
	if !ok {
		return RoomFurniItem{}, pos, false
	}
	isStall := false
	stallSign := ""
	switch propsType {
	case 1: // plantProps
		for k := 0; k < 3; k++ {
			if _, pCur, ok = readVL64(data, pCur); !ok {
				return RoomFurniItem{}, pos, false
			}
		}
	case 2: // stallProps
		isStall = true
		if stallSign, pCur, ok = readShockwaveInString(data, pCur); !ok { // signTitle
			return RoomFurniItem{}, pos, false
		}
		var prodCount int
		if prodCount, pCur, ok = readVL64(data, pCur); !ok || prodCount < 0 || prodCount > 100 {
			return RoomFurniItem{}, pos, false
		}
		for k := 0; k < prodCount; k++ {
			if _, pCur, ok = readShockwaveInString(data, pCur); !ok { // class
				return RoomFurniItem{}, pos, false
			}
			if _, pCur, ok = readShockwaveInString(data, pCur); !ok { // color
				return RoomFurniItem{}, pos, false
			}
		}
	case 3: // cookingProps
		if _, pCur, ok = readVL64(data, pCur); !ok { // canCookOn
			return RoomFurniItem{}, pos, false
		}
	}

	// expire (VL64) + accountBindExpiry (VL64)
	if _, pCur, ok = readVL64(data, pCur); !ok {
		return RoomFurniItem{}, pos, false
	}
	if _, pCur, ok = readVL64(data, pCur); !ok {
		return RoomFurniItem{}, pos, false
	}

	item := buildRoomFurniItem(idStr, cls, x, y, z, colors, stuffData)
	if isStall || strings.Contains(strings.ToLower(cls), "market_stall") {
		item.IsMarketStall = true
		item.StallSign = strings.TrimSpace(stallSign)
	}
	return item, pCur, true
}

func parseSingleActiveObjectLegacy(data []byte, pos int) (RoomFurniItem, int, bool) {
	idStr, p1, ok1 := readShockwaveInString(data, pos)
	if !ok1 || idStr == "" {
		return RoomFurniItem{}, pos, false
	}
	cls, p2, ok2 := readShockwaveInString(data, p1)
	if !ok2 || cls == "" {
		return RoomFurniItem{}, pos, false
	}
	x, p3, ok3 := readVL64(data, p2)
	y, p4, ok4 := readVL64(data, p3)
	_, p5, ok5 := readVL64(data, p4) // w
	_, p6, ok6 := readVL64(data, p5) // h
	_, p7, ok7 := readVL64(data, p6) // dir
	z, p8, ok8 := readShockwaveInString(data, p7)
	colors, p9, ok9 := readShockwaveInString(data, p8)
	_, p10, ok10 := readShockwaveInString(data, p9) // runtimeData
	if !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || !ok8 || !ok9 || !ok10 {
		return RoomFurniItem{}, pos, false
	}
	nextPos := p10
	state := ""
	if _, p11, ok11 := readVL64(data, p10); ok11 {
		if st, p12, ok12 := readShockwaveInString(data, p11); ok12 {
			state = st
			nextPos = p12
		}
	}
	return buildRoomFurniItem(idStr, cls, x, y, z, colors, state), nextPos, true
}

func buildRoomFurniItem(idStr, cls string, x, y int, z, colors, state string) RoomFurniItem {
	lower := strings.ToLower(cls)
	isDice := strings.Contains(lower, "dice") || strings.Contains(lower, "edice")
	return RoomFurniItem{
		ID:        idStr,
		Kind:      "Floor",
		ClassName: cls,
		Name:      formatFurniClassName(cls),
		ColorHex:  primaryFurniColor(colors),
		X:         x,
		Y:         y,
		Z:         z,
		State:     state,
		IsDice:    isDice,
	}
}

func parseDailyTasks(data []byte) []DailyTaskItem {
	cnt, pos, ok := readVL64(data, 0)
	if !ok || cnt <= 0 || cnt > 100 {
		return nil
	}
	tasks := make([]DailyTaskItem, 0, cnt)
	for i := 0; i < cnt; i++ {
		tid, p1, b1 := readVL64(data, pos)
		code, p2, b2 := readShockwaveInString(data, p1)
		qtype, p3, b3 := readShockwaveInString(data, p2)
		req, p4, b4 := readVL64(data, p3)
		rep, p5, b5 := readVL64(data, p4)
		st, p6, b6 := readVL64(data, p5)
		sec, p7, b7 := readVL64(data, p6)
		if !b1 || !b2 || !b3 || !b4 || !b5 || !b6 || !b7 {
			break
		}
		pos = p7
		// Skip reward list (count + reward ints) if present
		if rcnt, p8, okR := readVL64(data, pos); okR && rcnt >= 0 && rcnt <= 20 {
			p := p8
			for r := 0; r < rcnt; r++ {
				if _, p, okR = readVL64(data, p); !okR {
					break
				}
				if _, p, okR = readVL64(data, p); !okR {
					break
				}
			}
			pos = p
		}
		tasks = append(tasks, DailyTaskItem{
			TaskID:          tid,
			Code:            code,
			QuestType:       qtype,
			Repeats:         rep,
			RequiredRepeats: req,
			Status:          st,
			SecondsLeft:     sec,
		})
	}
	return tasks
}

// --- Wails-bound Suite State & Action Methods ---

func (a *App) GetSuiteState() SuiteState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// Group inventory items
	invIdx := make(map[string]int)
	invGroups := make([]InventoryItemGroup, 0, len(a.inventory))
	for _, it := range a.inventory {
		key := fmt.Sprintf("%s|%s|%s", it.ClassName, it.Kind, it.ColorHex)
		if idx, exists := invIdx[key]; exists {
			invGroups[idx].Quantity++
			invGroups[idx].ItemIDs = append(invGroups[idx].ItemIDs, it.ItemID)
		} else {
			invIdx[key] = len(invGroups)
			invGroups = append(invGroups, InventoryItemGroup{
				Quantity:  1,
				Name:      it.Name,
				ClassName: it.ClassName,
				Kind:      it.Kind,
				ColorHex:  it.ColorHex,
				ItemIDs:   []int{it.ItemID},
			})
		}
	}
	sort.Slice(invGroups, func(i, j int) bool {
		if invGroups[i].Quantity != invGroups[j].Quantity {
			return invGroups[i].Quantity > invGroups[j].Quantity
		}
		return strings.ToLower(invGroups[i].Name) < strings.ToLower(invGroups[j].Name)
	})

	// Room furni list (dice first, then by name)
	furni := make([]RoomFurniItem, 0, len(a.roomFurni))
	diceCount := 0
	stallCount := 0
	for _, f := range a.roomFurni {
		if f.IsDice {
			diceCount++
		}
		if f.IsMarketStall {
			stallCount++
		}
		furni = append(furni, f)
	}
	sort.Slice(furni, func(i, j int) bool {
		if furni[i].IsDice != furni[j].IsDice {
			return furni[i].IsDice
		}
		return strings.ToLower(furni[i].Name) < strings.ToLower(furni[j].Name)
	})

	banned := append([]BannedUser(nil), a.bannedUsers...)
	watch := append([]string(nil), a.watchlist...)
	alerts := append([]string(nil), a.modAlerts...)
	market := make([]MarketOfferRecord, len(a.marketRecords))
	copy(market, a.marketRecords)

	// Compute Live Market Median across distinct rooms (1 cheapest price per room)
	// so every item seen in 2+ rooms gets an instant, zero-API price guide.
	type mktItemKey struct {
		cls   string
		color string
	}
	roomPricesByItem := make(map[mktItemKey]map[int]int)
	for i := range market {
		rec := &market[i]
		if rec.RoomID <= 0 || rec.Stock <= 0 || rec.IsCoinOffer || !rec.ExchangeIsCoin || rec.PriceNum <= 0 {
			continue
		}
		k := mktItemKey{cls: strings.ToLower(rec.ClassName), color: normalizeColorKey(rec.ColorRaw)}
		rm := roomPricesByItem[k]
		if rm == nil {
			rm = make(map[int]int)
			roomPricesByItem[k] = rm
		}
		if prev, exists := rm[rec.RoomID]; !exists || rec.PriceNum < prev {
			rm[rec.RoomID] = rec.PriceNum
		}
	}
	medianByItem := make(map[mktItemKey]int, len(roomPricesByItem))
	roomCountByItem := make(map[mktItemKey]int, len(roomPricesByItem))
	for k, rm := range roomPricesByItem {
		if len(rm) == 0 {
			continue
		}
		vals := make([]int, 0, len(rm))
		for _, p := range rm {
			vals = append(vals, p)
		}
		sort.Ints(vals)
		mid := len(vals) / 2
		med := vals[mid]
		if len(vals)%2 == 0 {
			med = (vals[mid-1] + vals[mid]) / 2
		}
		medianByItem[k] = med
		roomCountByItem[k] = len(vals)
	}

	// Enrich recorded market offers with Live Market Median + cached Bobba.me guide values
	uncheckedSet := make(map[string]bool)
	for i := range market {
		rec := &market[i]
		if !rec.IsCoinOffer && rec.ExchangeIsCoin && rec.PriceNum > 0 {
			k := mktItemKey{cls: strings.ToLower(rec.ClassName), color: normalizeColorKey(rec.ColorRaw)}
			if med, ok := medianByItem[k]; ok && med > 0 {
				rec.MarketMedian = med
				rec.MarketRoomCount = roomCountByItem[k]
				rec.MarketDiff = med - rec.PriceNum
				rec.MarketDiffPct = (rec.MarketDiff * 100) / med
			}
		}
		if !rec.IsCoinOffer && strings.TrimSpace(rec.Name) != "" {
			key := strings.ToLower(strings.TrimSpace(rec.Name))
			if entry, ok := a.lookupBobbaEntryLocked(rec.Name); ok {
				if entry.Found && entry.Value > 0 {
					rec.BobbaValue = entry.Value
					rec.BobbaStatus = "found"
				} else {
					rec.BobbaStatus = "not_found"
				}
			} else {
				rec.BobbaStatus = ""
				uncheckedSet[key] = true
			}
		}
		if rec.ExchangeIsCoin && rec.PriceNum > 0 {
			rec.EffectiveCost = rec.PriceNum
		} else if !rec.ExchangeIsCoin && !isMultiRequirementOffer(*rec) && rec.ExchangeClass != "" && rec.ExchangeQty > 0 {
			exName := formatFurniClassName(rec.ExchangeClass)
			if exEntry, ok := a.lookupBobbaValueLocked(exName); ok {
				rec.EffectiveCost = exEntry.Value * rec.ExchangeQty
			}
		}
		if rec.BobbaValue > 0 && rec.EffectiveCost > 0 {
			rec.BobbaDiff = rec.BobbaValue - rec.EffectiveCost
			rec.BobbaDiffPct = (rec.BobbaDiff * 100) / rec.BobbaValue
		}
	}

	bobbaCached := 0
	bobbaNotFound := 0
	for _, e := range a.bobbaCache {
		if e.Found {
			bobbaCached++
		} else {
			bobbaNotFound++
		}
	}

	messenger := append([]MessengerEntry(nil), a.messengerLog...)

	return SuiteState{
		CurrentRoom: a.currentRoom,
		Currencies:  a.currencies,
		Inventory:   invGroups,
		InvTotal:    len(a.inventory),
		RoomFurni:   furni,
		DiceCount:   diceCount,
		Moderation: ModerationState{
			BannedUsers: banned,
			Watchlist:   watch,
			Alerts:      alerts,
		},
		Market:             market,
		MarketFlips:        computeMarketFlipsWithArchive(market, a.archivedFlips),
		RoomStallCount:  stallCount,
		AutoScanStalls:  a.autoScanStalls,
		ScanningStalls:  a.scanningStalls,
		ScanStatusText:  a.scanStatusText,
		BobbaCached:        bobbaCached,
		BobbaNotFound:      bobbaNotFound,
		BobbaUnchecked:     len(uncheckedSet),
		LastAutoRemovedMsg: a.lastAutoRemovedMsg,
		LastAutoRemovedSeq: a.lastAutoRemovedSeq,
		Messenger:          messenger,
	}
}

func (a *App) SetAutoScanStalls(enabled bool) {
	a.mu.Lock()
	a.autoScanStalls = enabled
	a.mu.Unlock()
}

func (a *App) StopStallScan() {
	a.mu.Lock()
	a.scanGen++
	a.scanningStalls = false
	a.scanStatusText = "Scan stopped"
	a.silentScanStalls = make(map[int]bool)
	a.mu.Unlock()
}

// ScanRoomStalls gently opens and closes each market stall in the current room
// (~450ms per stall) while suppressing the in-game popup so every stand's full
// stock and prices are recorded automatically.
func (a *App) ScanRoomStalls() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}

	a.mu.Lock()
	var stallIDs []int
	for _, f := range a.roomFurni {
		if !f.IsMarketStall {
			continue
		}
		if id, err := strconv.Atoi(strings.TrimSpace(f.ID)); err == nil && id > 0 {
			stallIDs = append(stallIDs, id)
		}
	}
	sort.Ints(stallIDs)
	if len(stallIDs) == 0 {
		a.mu.Unlock()
		return fmt.Errorf("no market stands found in this room")
	}
	a.scanGen++
	myGen := a.scanGen
	a.scanningStalls = true
	a.scanStatusText = fmt.Sprintf("Scanning 0 / %d stands…", len(stallIDs))
	a.silentScanStalls = make(map[int]bool, len(stallIDs))
	for _, id := range stallIDs {
		a.silentScanStalls[id] = true
	}
	a.mu.Unlock()

	go func() {
		total := len(stallIDs)
		for idx, id := range stallIDs {
			a.mu.Lock()
			if a.scanGen != myGen {
				a.mu.Unlock()
				return
			}
			a.scanStatusText = fmt.Sprintf("Scanning %d / %d stands…", idx+1, total)
			a.mu.Unlock()

			payload := encodeVL64Payload(id)
			a.ext.Send(g.Out.Id("PW_MARKET_STALL_OPEN"), payload)
			time.Sleep(300 * time.Millisecond)

			a.mu.RLock()
			cancelled := a.scanGen != myGen
			a.mu.RUnlock()
			if cancelled {
				return
			}
			a.ext.Send(g.Out.Id("PW_MARKET_STALL_CLOSE"), payload)
			time.Sleep(150 * time.Millisecond)
		}

		// Brief grace window for any last in-flight OPEN_MARKET reply, then clear silent flags.
		time.Sleep(350 * time.Millisecond)
		a.mu.Lock()
		if a.scanGen == myGen {
			a.scanningStalls = false
			a.scanStatusText = fmt.Sprintf("Scanned %d stands", total)
			a.silentScanStalls = make(map[int]bool)
		}
		a.mu.Unlock()
	}()
	return nil
}

func coinUnitValue(className string) (int, bool) {
	lower := strings.ToLower(strings.TrimSpace(className))
	if !strings.HasPrefix(lower, "cf_") {
		return 0, false
	}
	parts := strings.Split(lower, "_")
	if len(parts) < 2 {
		return 0, false
	}
	v, err := strconv.Atoi(parts[1])
	if err != nil || v <= 0 {
		return 0, false
	}
	return v, true
}

func normalizeColorKey(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// isMultiRequirementOffer returns true when a non-coin trade requires more than
// one distinct requirement slot (e.g. "1x Vanilla ICM + 1x Holo-girl" or "1x Item + 20c").
func isMultiRequirementOffer(r MarketOfferRecord) bool {
	if r.ExchangeIsCoin {
		return false
	}
	if r.ExchangeReqCount > 1 {
		return true
	}
	return strings.Contains(r.PriceText, " + ")
}

func computeMarketFlips(records []MarketOfferRecord) []MarketFlip {
	return computeMarketFlipsWithArchive(records, nil)
}

func computeMarketFlipsWithArchive(records []MarketOfferRecord, archived map[string]bool) []MarketFlip {
	type itemKey struct {
		cls   string
		color string
	}
	sellOffers := make(map[itemKey][]MarketOfferRecord) // stands selling item for coins
	buyOffers := make(map[itemKey][]MarketOfferRecord)  // stands paying coins for item
	var swapOffers []MarketOfferRecord                  // stands swapping 1 furni -> 1 furni

	for _, r := range records {
		if r.RoomID <= 0 || r.Stock <= 0 {
			continue
		}
		if !r.IsCoinOffer && r.ExchangeIsCoin && r.PriceNum > 0 {
			k := itemKey{cls: strings.ToLower(r.ClassName), color: normalizeColorKey(r.ColorRaw)}
			sellOffers[k] = append(sellOffers[k], r)
		} else if r.IsCoinOffer && !r.ExchangeIsCoin && !isMultiRequirementOffer(r) && r.ExchangeClass != "" && r.ExchangeQty > 0 && r.OfferCoinValue > 0 {
			k := itemKey{cls: strings.ToLower(r.ExchangeClass), color: normalizeColorKey(r.ExchangeColorRaw)}
			buyOffers[k] = append(buyOffers[k], r)
		} else if !r.IsCoinOffer && !r.ExchangeIsCoin && !isMultiRequirementOffer(r) && r.ExchangeClass != "" && r.ExchangeQty > 0 {
			swapOffers = append(swapOffers, r)
		}
	}

	var flips []MarketFlip

	roomLabel := func(name, owner string, id int) string {
		if name != "" && owner != "" {
			return fmt.Sprintf("%s (%s • #%d)", name, owner, id)
		}
		if name != "" {
			return fmt.Sprintf("%s (#%d)", name, id)
		}
		return fmt.Sprintf("Room #%d", id)
	}
	stallLabel := func(name string, id int) string {
		if name != "" {
			return name
		}
		return fmt.Sprintf("Stand #%d", id)
	}
	cheapestSellerNotIn := func(k itemKey, excludeRoom1, excludeRoom2 int) *MarketOfferRecord {
		var best *MarketOfferRecord
		list := sellOffers[k]
		for i := range list {
			s := &list[i]
			if s.RoomID == excludeRoom1 || s.RoomID == excludeRoom2 {
				continue
			}
			if best == nil || s.PriceNum < best.PriceNum {
				best = s
			}
		}
		return best
	}

	// 1. Direct coin arbitrage (FLIP): buy from a sell-stand in Room A, sell into a buy-stand in Room B.
	for k, sellers := range sellOffers {
		buyers := buyOffers[k]
		if len(buyers) == 0 {
			continue
		}
		for _, s := range sellers {
			for _, b := range buyers {
				if s.RoomID == b.RoomID {
					continue // never flip inside the same room
				}
				sellPayout := b.OfferCoinValue / b.ExchangeQty
				profit := sellPayout - s.PriceNum
				if profit <= 0 {
					continue
				}
				flips = append(flips, MarketFlip{
					Kind:          "arbitrage",
					ItemName:      s.Name,
					ClassName:     s.ClassName,
					ColorHex:      s.ColorHex,
					ProfitCredits: profit,
					IsGuaranteed:  true,
					Summary:       fmt.Sprintf("Instant cash flip: spend %dc to buy 1x %s, then immediately drop it into another room's buy-stand for %dc. You walk away with +%dc in coins right away.", s.PriceNum, s.Name, sellPayout, profit),
					Steps: []FlipStep{
						{
							Action:   "BUY",
							Title:    fmt.Sprintf("1x %s — %dc", s.Name, s.PriceNum),
							Detail:   fmt.Sprintf("%s • %s • %d in stock", s.RoomName, stallLabel(s.StallName, s.StallID), s.Stock),
							RoomID:   s.RoomID,
							RoomName: s.RoomName,
							StallID:  s.StallID,
						},
						{
							Action:   "SELL",
							Title:    fmt.Sprintf("Sell for %dc (+%dc instant)", sellPayout, profit),
							Detail:   fmt.Sprintf("%s • %s • %d left", b.RoomName, stallLabel(b.StallName, b.StallID), b.Stock),
							RoomID:   b.RoomID,
							RoomName: b.RoomName,
							StallID:  b.StallID,
						},
					},
					BuyPrice:      s.PriceNum,
					BuyPriceText:  fmt.Sprintf("Pay %dc", s.PriceNum),
					BuyStock:      s.Stock,
					BuyRoomID:     s.RoomID,
					BuyRoomName:   s.RoomName,
					BuyRoomOwner:  s.RoomOwner,
					BuyStallID:    s.StallID,
					BuyStallName:  s.StallName,
					SellPrice:     sellPayout,
					SellPriceText: fmt.Sprintf("Pays %dc instantly", sellPayout),
					SellStock:     b.Stock,
					SellRoomID:    b.RoomID,
					SellRoomName:  b.RoomName,
					SellRoomOwner: b.RoomOwner,
					SellStallID:   b.StallID,
					SellStallName: b.StallName,
				})
			}
		}
	}

	// Index swaps by their input item so we can also discover 2-hop swap chains (A -> B -> C).
	swapsByIn := make(map[itemKey][]MarketOfferRecord)
	for _, sw := range swapOffers {
		inK := itemKey{cls: strings.ToLower(sw.ExchangeClass), color: normalizeColorKey(sw.ExchangeColorRaw)}
		swapsByIn[inK] = append(swapsByIn[inK], sw)
	}

	// 2. Item-to-Item 1-hop & 2-hop Chains and Swap Upgrades
	seenSwapSig := make(map[string]bool)
	for _, sw := range swapOffers {
		inKey := itemKey{cls: strings.ToLower(sw.ExchangeClass), color: normalizeColorKey(sw.ExchangeColorRaw)}
		outKey := itemKey{cls: strings.ToLower(sw.ClassName), color: normalizeColorKey(sw.ColorRaw)}

		inSellers := sellOffers[inKey]
		outBuyers := buyOffers[outKey]
		foundChain := false

		// 2a. 1-hop instant coin CHAIN: Buy A -> Swap for B -> Sell B to Buy-Stand for coins.
		for _, s := range inSellers {
			if s.RoomID == sw.RoomID {
				continue
			}
			totalCost := s.PriceNum * sw.ExchangeQty
			for _, b := range outBuyers {
				if b.RoomID == sw.RoomID || b.RoomID == s.RoomID {
					continue
				}
				payout := b.OfferCoinValue / b.ExchangeQty
				profit := payout - totalCost
				if profit <= 0 {
					continue
				}
				foundChain = true
				flips = append(flips, MarketFlip{
					Kind:          "chain",
					ItemName:      fmt.Sprintf("%dx %s → %s", sw.ExchangeQty, s.Name, sw.Name),
					ClassName:     sw.ClassName,
					ColorHex:      sw.ColorHex,
					ProfitCredits: profit,
					IsGuaranteed:  true,
					Summary:       fmt.Sprintf("Instant coin chain: spend %dc on %dx %s, swap them for 1x %s, then cash out that %s into a buy-stand for %dc (+%dc guaranteed).", totalCost, sw.ExchangeQty, s.Name, sw.Name, sw.Name, payout, profit),
					Steps: []FlipStep{
						{
							Action:   "BUY",
							Title:    fmt.Sprintf("%dx %s — %dc (%dc ea)", sw.ExchangeQty, s.Name, totalCost, s.PriceNum),
							Detail:   fmt.Sprintf("%s • %s • %d in stock", s.RoomName, stallLabel(s.StallName, s.StallID), s.Stock),
							RoomID:   s.RoomID,
							RoomName: s.RoomName,
							StallID:  s.StallID,
						},
						{
							Action:   "SWAP",
							Title:    fmt.Sprintf("Give %dx %s → Get 1x %s", sw.ExchangeQty, s.Name, sw.Name),
							Detail:   fmt.Sprintf("%s • %s • %d in stock", sw.RoomName, stallLabel(sw.StallName, sw.StallID), sw.Stock),
							RoomID:   sw.RoomID,
							RoomName: sw.RoomName,
							StallID:  sw.StallID,
						},
						{
							Action:   "SELL",
							Title:    fmt.Sprintf("Sell for %dc (+%dc instant)", payout, profit),
							Detail:   fmt.Sprintf("%s • %s • %d left", b.RoomName, stallLabel(b.StallName, b.StallID), b.Stock),
							RoomID:   b.RoomID,
							RoomName: b.RoomName,
							StallID:  b.StallID,
						},
					},
					BuyPrice:      totalCost,
					BuyPriceText:  fmt.Sprintf("Pay %dc", totalCost),
					BuyStock:      s.Stock,
					BuyRoomID:     s.RoomID,
					BuyRoomName:   s.RoomName,
					BuyRoomOwner:  s.RoomOwner,
					BuyStallID:    s.StallID,
					BuyStallName:  s.StallName,
					SellPrice:     payout,
					SellPriceText: fmt.Sprintf("Pays %dc instantly", payout),
					SellStock:     b.Stock,
					SellRoomID:    b.RoomID,
					SellRoomName:  b.RoomName,
					SellRoomOwner: b.RoomOwner,
					SellStallID:   b.StallID,
					SellStallName: b.StallName,
				})
			}
		}

		// 2b. 1-hop Market-priced SWAP upgrade:
		// Buy qty*A at cheapest Sell-Stand -> Swap for B -> B's cheapest market price is higher than what you paid.
		cheapestIn := cheapestSellerNotIn(inKey, sw.RoomID, 0)
		if !foundChain && cheapestIn != nil {
			cheapestOut := cheapestSellerNotIn(outKey, sw.RoomID, 0)
			if cheapestOut != nil {
				totalCost := cheapestIn.PriceNum * sw.ExchangeQty
				estValue := cheapestOut.PriceNum
				profit := estValue - totalCost
				if profit > 0 {
					foundChain = true
					bobbaNote := ""
					if sw.BobbaValue > 0 {
						bobbaNote = fmt.Sprintf(" • Bobba guide: %dc", sw.BobbaValue)
					}
					sig := fmt.Sprintf("1hop|%s|%s|%d|%d", inKey.cls, outKey.cls, cheapestIn.RoomID, sw.RoomID)
					if !seenSwapSig[sig] {
						seenSwapSig[sig] = true
						flips = append(flips, MarketFlip{
							Kind:          "swap",
							ItemName:      fmt.Sprintf("%dx %s → %s", sw.ExchangeQty, cheapestIn.Name, sw.Name),
							ClassName:     sw.ClassName,
							ColorHex:      sw.ColorHex,
							ProfitCredits: profit,
							IsGuaranteed:  false,
							Summary:       fmt.Sprintf("You spend %dc total and end up holding 1x %s. Nobody else is selling %s for less than %dc%s — so if you resell it yourself in your own stand or trade for ~%dc, you make ~+%dc profit (not instant; you have to resell the item).", totalCost, sw.Name, sw.Name, estValue, bobbaNote, estValue, profit),
							Steps: []FlipStep{
								{
									Action:   "BUY",
									Title:    fmt.Sprintf("%dx %s — %dc (%dc ea)", sw.ExchangeQty, cheapestIn.Name, totalCost, cheapestIn.PriceNum),
									Detail:   fmt.Sprintf("%s • %s • %d in stock", cheapestIn.RoomName, stallLabel(cheapestIn.StallName, cheapestIn.StallID), cheapestIn.Stock),
									RoomID:   cheapestIn.RoomID,
									RoomName: cheapestIn.RoomName,
									StallID:  cheapestIn.StallID,
								},
								{
									Action:   "SWAP",
									Title:    fmt.Sprintf("Give %dx %s → Get 1x %s", sw.ExchangeQty, cheapestIn.Name, sw.Name),
									Detail:   fmt.Sprintf("%s • %s • %d in stock", sw.RoomName, stallLabel(sw.StallName, sw.StallID), sw.Stock),
									RoomID:   sw.RoomID,
									RoomName: sw.RoomName,
									StallID:  sw.StallID,
								},
								{
									Action:   "RESELL",
									Title:    fmt.Sprintf("Lowest market: %dc (~+%dc)", estValue, profit),
									Detail:   fmt.Sprintf("Seen in %s%s • Resell yourself", cheapestOut.RoomName, bobbaNote),
									RoomID:   cheapestOut.RoomID,
									RoomName: cheapestOut.RoomName,
									StallID:  cheapestOut.StallID,
								},
							},
							BuyPrice:      totalCost,
							BuyPriceText:  fmt.Sprintf("Pay %dc", totalCost),
							BuyStock:      cheapestIn.Stock,
							BuyRoomID:     cheapestIn.RoomID,
							BuyRoomName:   cheapestIn.RoomName,
							BuyRoomOwner:  cheapestIn.RoomOwner,
							BuyStallID:    cheapestIn.StallID,
							BuyStallName:  cheapestIn.StallName,
							SellPrice:     estValue,
							SellPriceText: fmt.Sprintf("Worth %dc (resell)%s", estValue, bobbaNote),
							SellStock:     sw.Stock,
							SellRoomID:    sw.RoomID,
							SellRoomName:  sw.RoomName,
							SellRoomOwner: sw.RoomOwner,
							SellStallID:   sw.StallID,
							SellStallName: sw.StallName,
						})
					}
				}
			}
		}

		// 2c. 2-hop Swap Chain: Buy A -> Swap A->B (sw) -> Swap B->C (sw2) -> Sell C (instant CHAIN) or Value C (SWAP).
		if cheapestIn != nil {
			for _, sw2 := range swapsByIn[outKey] {
				if sw2.RoomID == cheapestIn.RoomID {
					continue
				}
				out2Key := itemKey{cls: strings.ToLower(sw2.ClassName), color: normalizeColorKey(sw2.ColorRaw)}
				if out2Key == inKey {
					continue // skip trivial back-and-forth
				}
				totalQtyA := sw.ExchangeQty * sw2.ExchangeQty
				if totalQtyA <= 0 || totalQtyA > 20 || cheapestIn.Stock < totalQtyA || sw.Stock < sw2.ExchangeQty {
					continue
				}
				totalCost := cheapestIn.PriceNum * totalQtyA

				// Check if C has a direct coin Buy-Stand (instant 2-hop CHAIN!)
				hitInstant2Hop := false
				for _, b := range buyOffers[out2Key] {
					if b.RoomID == cheapestIn.RoomID || b.RoomID == sw.RoomID || b.RoomID == sw2.RoomID {
						continue
					}
					payout := b.OfferCoinValue / b.ExchangeQty
					profit := payout - totalCost
					if profit <= 0 {
						continue
					}
					hitInstant2Hop = true
					flips = append(flips, MarketFlip{
						Kind:          "chain",
						ItemName:      fmt.Sprintf("%s → %s → %s", cheapestIn.Name, sw.Name, sw2.Name),
						ClassName:     sw2.ClassName,
						ColorHex:      sw2.ColorHex,
						ProfitCredits: profit,
						IsGuaranteed:  true,
						Summary:       fmt.Sprintf("2-hop instant coin chain: buy %dx %s for %dc, swap to %dx %s, swap to %s, then sell for %dc (+%dc guaranteed).", totalQtyA, cheapestIn.Name, totalCost, sw2.ExchangeQty, sw.Name, sw2.Name, payout, profit),
						Steps: []FlipStep{
							{
								Action:   "BUY",
								Title:    fmt.Sprintf("Buy %dx %s for %dc (%dc each)", totalQtyA, cheapestIn.Name, totalCost, cheapestIn.PriceNum),
								Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(cheapestIn.StallName, cheapestIn.StallID), roomLabel(cheapestIn.RoomName, cheapestIn.RoomOwner, cheapestIn.RoomID), cheapestIn.Stock),
								RoomID:   cheapestIn.RoomID,
								RoomName: cheapestIn.RoomName,
							},
							{
								Action:   "SWAP",
								Title:    fmt.Sprintf("Swap %dx %s → %dx %s", totalQtyA, cheapestIn.Name, sw2.ExchangeQty, sw.Name),
								Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(sw.StallName, sw.StallID), roomLabel(sw.RoomName, sw.RoomOwner, sw.RoomID), sw.Stock),
								RoomID:   sw.RoomID,
								RoomName: sw.RoomName,
							},
							{
								Action:   "SWAP",
								Title:    fmt.Sprintf("Swap %dx %s → 1x %s", sw2.ExchangeQty, sw.Name, sw2.Name),
								Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(sw2.StallName, sw2.StallID), roomLabel(sw2.RoomName, sw2.RoomOwner, sw2.RoomID), sw2.Stock),
								RoomID:   sw2.RoomID,
								RoomName: sw2.RoomName,
							},
							{
								Action:   "SELL",
								Title:    fmt.Sprintf("Sell 1x %s for %dc (%s)", sw2.Name, payout, b.Name),
								Detail:   fmt.Sprintf("%s • %s • Stand stock: %dx", stallLabel(b.StallName, b.StallID), roomLabel(b.RoomName, b.RoomOwner, b.RoomID), b.Stock),
								RoomID:   b.RoomID,
								RoomName: b.RoomName,
							},
						},
						BuyPrice:      totalCost,
						BuyPriceText:  fmt.Sprintf("%dc for %dx %s", totalCost, totalQtyA, cheapestIn.Name),
						BuyStock:      cheapestIn.Stock,
						BuyRoomID:     cheapestIn.RoomID,
						BuyRoomName:   cheapestIn.RoomName,
						BuyRoomOwner:  cheapestIn.RoomOwner,
						BuyStallName:  cheapestIn.StallName,
						SellPrice:     payout,
						SellPriceText: fmt.Sprintf("%dc", payout),
						SellStock:     b.Stock,
						SellRoomID:    b.RoomID,
						SellRoomName:  b.RoomName,
						SellRoomOwner: b.RoomOwner,
						SellStallName: b.StallName,
					})
				}

				// Otherwise check 2-hop market value upgrade (only if significantly profitable, >= 15c)
				if !hitInstant2Hop {
					cheapestOut2 := cheapestSellerNotIn(out2Key, sw2.RoomID, sw.RoomID)
					if cheapestOut2 != nil {
						estValue := cheapestOut2.PriceNum
						profit := estValue - totalCost
						if profit >= 15 {
							sig := fmt.Sprintf("2hop|%s|%s|%s|%d", inKey.cls, outKey.cls, out2Key.cls, sw2.RoomID)
							if !seenSwapSig[sig] {
								seenSwapSig[sig] = true
								flips = append(flips, MarketFlip{
									Kind:          "swap",
									ItemName:      fmt.Sprintf("%s → %s → %s", cheapestIn.Name, sw.Name, sw2.Name),
									ClassName:     sw2.ClassName,
									ColorHex:      sw2.ColorHex,
									ProfitCredits: profit,
									IsGuaranteed:  false,
									Summary:       fmt.Sprintf("2-hop swap upgrade: buy %dx %s (%dc), swap to %s, then swap to %s — worth %dc at cheapest market listing (+%dc est).", totalQtyA, cheapestIn.Name, totalCost, sw.Name, sw2.Name, estValue, profit),
									Steps: []FlipStep{
										{
											Action:   "BUY",
											Title:    fmt.Sprintf("Buy %dx %s for %dc (%dc each)", totalQtyA, cheapestIn.Name, totalCost, cheapestIn.PriceNum),
											Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(cheapestIn.StallName, cheapestIn.StallID), roomLabel(cheapestIn.RoomName, cheapestIn.RoomOwner, cheapestIn.RoomID), cheapestIn.Stock),
											RoomID:   cheapestIn.RoomID,
											RoomName: cheapestIn.RoomName,
										},
										{
											Action:   "SWAP",
											Title:    fmt.Sprintf("Swap %dx %s → %dx %s", totalQtyA, cheapestIn.Name, sw2.ExchangeQty, sw.Name),
											Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(sw.StallName, sw.StallID), roomLabel(sw.RoomName, sw.RoomOwner, sw.RoomID), sw.Stock),
											RoomID:   sw.RoomID,
											RoomName: sw.RoomName,
										},
										{
											Action:   "SWAP",
											Title:    fmt.Sprintf("Swap %dx %s → 1x %s", sw2.ExchangeQty, sw.Name, sw2.Name),
											Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(sw2.StallName, sw2.StallID), roomLabel(sw2.RoomName, sw2.RoomOwner, sw2.RoomID), sw2.Stock),
											RoomID:   sw2.RoomID,
											RoomName: sw2.RoomName,
										},
										{
											Action:   "VALUE",
											Title:    fmt.Sprintf("Resell / Keep 1x %s (cheapest market: %dc)", sw2.Name, estValue),
											Detail:   fmt.Sprintf("Cheapest other listing seen at %dc in %s", estValue, roomLabel(cheapestOut2.RoomName, cheapestOut2.RoomOwner, cheapestOut2.RoomID)),
											RoomID:   cheapestOut2.RoomID,
											RoomName: cheapestOut2.RoomName,
										},
									},
									BuyPrice:      totalCost,
									BuyPriceText:  fmt.Sprintf("%dc (%dx %dc)", totalCost, totalQtyA, cheapestIn.PriceNum),
									BuyStock:      cheapestIn.Stock,
									BuyRoomID:     cheapestIn.RoomID,
									BuyRoomName:   cheapestIn.RoomName,
									BuyRoomOwner:  cheapestIn.RoomOwner,
									BuyStallName:  cheapestIn.StallName,
									SellPrice:     estValue,
									SellPriceText: fmt.Sprintf("2-hop swap • Cheapest market: %dc", estValue),
									SellStock:     sw2.Stock,
									SellRoomID:    sw2.RoomID,
									SellRoomName:  sw2.RoomName,
									SellRoomOwner: sw2.RoomOwner,
									SellStallName: sw2.StallName,
								})
							}
						}
					}
				}
			}
		}

		// 3. Bobba-valued Item-to-Item Swap fallback (when both sides have known Bobba values).
		if !foundChain && sw.BobbaValue > 0 && sw.EffectiveCost > 0 && sw.BobbaDiff > 0 {
			exName := formatFurniClassName(sw.ExchangeClass)
			flips = append(flips, MarketFlip{
				Kind:          "swap",
				ItemName:      fmt.Sprintf("%dx %s → %s", sw.ExchangeQty, exName, sw.Name),
				ClassName:     sw.ClassName,
				ColorHex:      sw.ColorHex,
				ProfitCredits: sw.BobbaDiff,
				IsGuaranteed:  false,
				Summary:       fmt.Sprintf("Bobba-valued swap: trade %s (Bobba ~%dc) for %s (Bobba ~%dc) for an estimated +%dc value gain.", sw.PriceText, sw.EffectiveCost, sw.Name, sw.BobbaValue, sw.BobbaDiff),
				Steps: []FlipStep{
					{
						Action:   "SWAP",
						Title:    fmt.Sprintf("Swap %s → 1x %s", sw.PriceText, sw.Name),
						Detail:   fmt.Sprintf("%s • %s • Stock: %dx", stallLabel(sw.StallName, sw.StallID), roomLabel(sw.RoomName, sw.RoomOwner, sw.RoomID), sw.Stock),
						RoomID:   sw.RoomID,
						RoomName: sw.RoomName,
					},
					{
						Action: "VALUE",
						Title:  fmt.Sprintf("Value comparison: ~%dc given vs ~%dc received (Bobba.me)", sw.EffectiveCost, sw.BobbaValue),
						Detail: fmt.Sprintf("Estimated +%dc gain based on Bobba.me guide prices", sw.BobbaDiff),
					},
				},
				BuyPrice:      sw.EffectiveCost,
				BuyPriceText:  fmt.Sprintf("Give %s (~%dc)", sw.PriceText, sw.EffectiveCost),
				BuyStock:      sw.Stock,
				BuyRoomID:     sw.RoomID,
				BuyRoomName:   sw.RoomName,
				BuyRoomOwner:  sw.RoomOwner,
				BuyStallName:  sw.StallName,
				SellPrice:     sw.BobbaValue,
				SellPriceText: fmt.Sprintf("Get %s (Bobba ~%dc)", sw.Name, sw.BobbaValue),
			})
		}
	}

	// 4. Bobba Under Value (bobba_under): coin-priced stands selling below imported Bobba guide value.
	for _, r := range records {
		if r.RoomID <= 0 || r.Stock <= 0 || r.IsCoinOffer || !r.ExchangeIsCoin || r.PriceNum <= 0 {
			continue
		}
		if r.BobbaValue <= 0 || r.BobbaDiff <= 0 {
			continue
		}
		valueDetail := "Based on imported Bobba CSV guide value"
		if r.MarketMedian > 0 {
			valueDetail = fmt.Sprintf("Live market avg: %dc across %d room(s)", r.MarketMedian, r.MarketRoomCount)
		}
		flips = append(flips, MarketFlip{
			Kind:          "bobba_under",
			ItemName:      r.Name,
			ClassName:     r.ClassName,
			ColorHex:      r.ColorHex,
			ProfitCredits: r.BobbaDiff,
			IsGuaranteed:  false,
			Summary:       fmt.Sprintf("Listed below Bobba value: buy 1x %s for %dc (Bobba %dc, +%dc / %d%% below).", r.Name, r.PriceNum, r.BobbaValue, r.BobbaDiff, r.BobbaDiffPct),
			Steps: []FlipStep{
				{
					Action:   "BUY",
					Title:    fmt.Sprintf("1x %s — %dc", r.Name, r.PriceNum),
					Detail:   fmt.Sprintf("%s • %s • %d in stock", r.RoomName, stallLabel(r.StallName, r.StallID), r.Stock),
					RoomID:   r.RoomID,
					RoomName: r.RoomName,
					StallID:  r.StallID,
				},
				{
					Action: "VALUE",
					Title:  fmt.Sprintf("Bobba guide value: %dc (+%dc / %d%% below)", r.BobbaValue, r.BobbaDiff, r.BobbaDiffPct),
					Detail: valueDetail,
				},
			},
			BuyPrice:      r.PriceNum,
			BuyPriceText:  fmt.Sprintf("Pay %dc", r.PriceNum),
			BuyStock:      r.Stock,
			BuyRoomID:     r.RoomID,
			BuyRoomName:   r.RoomName,
			BuyRoomOwner:  r.RoomOwner,
			BuyStallID:    r.StallID,
			BuyStallName:  r.StallName,
			SellPrice:     r.BobbaValue,
			SellPriceText: fmt.Sprintf("Bobba %dc (-%d%%)", r.BobbaValue, r.BobbaDiffPct),
		})
	}

	for i := range flips {
		f := &flips[i]
		f.Key = fmt.Sprintf("%s|%s|%d|%d|%d|%d", f.Kind, strings.ToLower(f.ClassName), f.BuyRoomID, f.BuyStallID, f.SellRoomID, f.SellStallID)
		if archived != nil && archived[f.Key] {
			f.Archived = true
		}
	}
	order := map[string]int{"arbitrage": 0, "chain": 1, "swap": 2, "bobba_under": 3}
	sort.Slice(flips, func(i, j int) bool {
		if order[flips[i].Kind] != order[flips[j].Kind] {
			return order[flips[i].Kind] < order[flips[j].Kind]
		}
		if flips[i].ProfitCredits != flips[j].ProfitCredits {
			return flips[i].ProfitCredits > flips[j].ProfitCredits
		}
		return flips[i].ItemName < flips[j].ItemName
	})
	return flips
}

func (a *App) upsertMarketRecordLocked(rec MarketOfferRecord) {
	for i := range a.marketRecords {
		if a.marketRecords[i].Key == rec.Key {
			a.marketRecords[i] = rec
			return
		}
	}
	a.marketRecords = append(a.marketRecords, rec)
}

// parseOpenMarket1260 parses IN 1260 (handle_open_market) verified from live Origins capture:
// stallId(vl64), f1(vl64), signText(str), offerCount(vl64), offers...
func parseOpenMarket1260(data []byte) (int, string, []MarketOfferRecord, bool) {
	stallID, p1, ok1 := readVL64(data, 0)
	_, p2, ok2 := readVL64(data, p1)
	signText, p3, ok3 := readShockwaveInString(data, p2)
	offerCount, pos, ok4 := readVL64(data, p3)
	if !ok1 || !ok2 || !ok3 || !ok4 || offerCount < 0 || offerCount > 200 {
		return 0, "", nil, false
	}
	offers := make([]MarketOfferRecord, 0, offerCount)
	for i := 0; i < offerCount; i++ {
		rec, next, ok := parseSingleMarketOffer(data, pos)
		if !ok {
			break
		}
		offers = append(offers, rec)
		pos = next
	}
	return stallID, strings.TrimSpace(signText), offers, true
}

func formatExchangePrice(exchangeClass string, qty int) (string, int, bool) {
	clean := strings.TrimSpace(exchangeClass)
	if unitVal, ok := coinUnitValue(clean); ok {
		total := unitVal * qty
		return fmt.Sprintf("%dc (%dx %dc)", total, qty, unitVal), total, true
	}
	if clean == "" {
		return fmt.Sprintf("%dc", qty), qty, true
	}
	return fmt.Sprintf("%dx %s", qty, formatFurniClassName(clean)), qty, false
}

// parseSingleMarketOffer matches live Habbo Origins OPEN_MARKET(1260) offers:
// offerId(vl64), isShowcased(vl64), stock(vl64), type(str), class(str), color(str),
// dimensions(str), stuffdata(str), exchangeCount(vl64), [class(str), qty(vl64), color(str)]...
func parseSingleMarketOffer(data []byte, pos int) (MarketOfferRecord, int, bool) {
	offerID, p1, ok1 := readVL64(data, pos)
	_, p2, ok2 := readVL64(data, p1) // isShowcased
	stock, p3, ok3 := readVL64(data, p2)
	otype, p4, ok4 := readShockwaveInString(data, p3)
	cls, p5, ok5 := readShockwaveInString(data, p4)
	color, p6, ok6 := readShockwaveInString(data, p5)
	_, p7, ok7 := readShockwaveInString(data, p6) // dimensions
	_, p8, ok8 := readShockwaveInString(data, p7) // stuffdata
	exCount, cur, ok9 := readVL64(data, p8)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 || !ok8 || !ok9 || exCount < 0 || exCount > 20 {
		return MarketOfferRecord{}, pos, false
	}
	var priceParts []string
	var coinBreakdown []string
	priceNum := 0
	allExchangeCoins := exCount > 0
	firstExClass := ""
	firstExColor := ""
	firstExQty := 0
	for i := 0; i < exCount; i++ {
		exClass, q1, b1 := readShockwaveInString(data, cur)
		exQty, q2, b2 := readVL64(data, q1)
		exCol, q3, b3 := readShockwaveInString(data, q2)
		if !b1 || !b2 || !b3 {
			return MarketOfferRecord{}, pos, false
		}
		label, num, isCoin := formatExchangePrice(exClass, exQty)
		if !isCoin {
			allExchangeCoins = false
		} else {
			priceNum += num
			if unitVal, ok := coinUnitValue(exClass); ok {
				coinBreakdown = append(coinBreakdown, fmt.Sprintf("%dx %dc", exQty, unitVal))
			} else {
				coinBreakdown = append(coinBreakdown, fmt.Sprintf("%dc", num))
			}
		}
		if i == 0 {
			firstExClass = exClass
			firstExColor = exCol
			firstExQty = exQty
			if !isCoin {
				priceNum = num
			}
		}
		priceParts = append(priceParts, label)
		cur = q3
	}
	kind := "Wall"
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(otype)), "S") {
		kind = "Floor"
	}
	priceText := strings.Join(priceParts, " + ")
	if allExchangeCoins && priceNum > 0 {
		priceText = fmt.Sprintf("%dc (%s)", priceNum, strings.Join(coinBreakdown, " + "))
	}
	if priceText == "" {
		priceText = "—"
	}
	offerCoinVal, isCoinOffer := coinUnitValue(cls)
	return MarketOfferRecord{
		OfferID:          offerID,
		Stock:            stock,
		Kind:             kind,
		ClassName:        cls,
		Name:             formatFurniClassName(cls),
		ColorRaw:         color,
		ColorHex:         primaryFurniColor(color),
		PriceText:        priceText,
		PriceNum:         priceNum,
		IsCoinOffer:      isCoinOffer,
		OfferCoinValue:   offerCoinVal,
		ExchangeIsCoin:   allExchangeCoins,
		ExchangeClass:    firstExClass,
		ExchangeColorRaw: firstExColor,
		ExchangeQty:      firstExQty,
		ExchangeReqCount: exCount,
	}, cur, true
}

func (a *App) GoToRoom(roomID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if roomID <= 0 {
		return fmt.Errorf("invalid room ID: %d", roomID)
	}
	a.mu.Lock()
	a.lastGoRoomID = roomID
	a.lastGoRoomAt = time.Now()
	a.pendingGotoRoomID = roomID
	a.pendingGotoGen++
	myGen := a.pendingGotoGen
	a.mu.Unlock()

	// Send TRYFLAT(57); GOTOFLAT(59) will fire as soon as IN 41 (FLAT_LETIN) arrives,
	// with a 750ms fallback in case FLAT_LETIN is already satisfied.
	a.ext.Send(g.Out.Id("PW_TRYFLAT"), []byte(fmt.Sprintf("%d/", roomID)))
	go func() {
		time.Sleep(750 * time.Millisecond)
		a.mu.Lock()
		rid := 0
		if a.pendingGotoGen == myGen && a.pendingGotoRoomID == roomID {
			rid = a.pendingGotoRoomID
			a.pendingGotoRoomID = 0
		}
		a.mu.Unlock()
		if rid > 0 && a.ext != nil {
			a.ext.Send(g.Out.Id("PW_GOTOFLAT"), []byte(strconv.Itoa(rid)))
		}
	}()
	return nil
}

// RemoveRoomFromMarket removes all recorded market offers for roomID and marks
// the room closed/unselected in Room Tour so it won't pollute Market Watcher or Profit Flips.
func (a *App) RemoveRoomFromMarket(roomID int) (int, error) {
	if roomID <= 0 {
		return 0, fmt.Errorf("invalid room ID: %d", roomID)
	}
	removed, _ := a.removeRoomFromMarketInternal(roomID, "Removed")
	return removed, nil
}

func (a *App) removeRoomFromMarketInternal(roomID int, tourStatus string) (int, string) {
	a.mu.Lock()
	kept := make([]MarketOfferRecord, 0, len(a.marketRecords))
	removed := 0
	roomName := ""
	for _, r := range a.marketRecords {
		if r.RoomID == roomID {
			removed++
			if roomName == "" && r.RoomName != "" {
				roomName = r.RoomName
			}
			continue
		}
		kept = append(kept, r)
	}
	a.marketRecords = kept

	tourChanged := false
	if tr, ok := a.tourRooms[roomID]; ok {
		if roomName == "" && tr.Name != "" {
			roomName = tr.Name
		}
		tr.Selected = false
		tr.Door = "closed"
		tr.Status = tourStatus
		a.tourRooms[roomID] = tr
		tourChanged = true
	}
	a.mu.Unlock()

	if removed > 0 {
		a.saveMarketRecordsAsync()
	}
	if tourChanged {
		a.saveTourRoomsAsync()
	}
	return removed, roomName
}

// OpenMarketStall immediately sends MARKET_STALL_OPEN (OUT 3410) for stallID
// in the current room without reloading the room.
func (a *App) OpenMarketStall(stallID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if stallID <= 0 {
		return fmt.Errorf("invalid stall ID: %d", stallID)
	}
	a.mu.Lock()
	delete(a.silentScanStalls, stallID)
	a.mu.Unlock()
	a.ext.Send(g.Out.Id("PW_MARKET_STALL_OPEN"), encodeVL64Payload(stallID))
	return nil
}

// GoToRoomAndOpenStall enters roomID (if not already there) and automatically
// opens stallID (OUT 3410 MARKET_STALL_OPEN) once the room finishes loading so
// you don't have to hunt for the stand.
func (a *App) GoToRoomAndOpenStall(roomID int, stallID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if stallID <= 0 {
		return a.GoToRoom(roomID)
	}
	a.mu.Lock()
	alreadyInRoom := roomID > 0 && a.currentRoom.ID == roomID
	delete(a.silentScanStalls, stallID)
	if !alreadyInRoom {
		a.pendingOpenRoomID = roomID
		a.pendingOpenStallID = stallID
	}
	a.mu.Unlock()

	if alreadyInRoom {
		a.ext.Send(g.Out.Id("PW_MARKET_STALL_OPEN"), encodeVL64Payload(stallID))
		return nil
	}
	return a.GoToRoom(roomID)
}

func (a *App) RefreshCurrencies() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_GET_CREDITS"))
	a.ext.Send(g.Out.Id("PW_GET_CORE_BALANCES"))
	return nil
}

func (a *App) RefreshInventory() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_GETSTRIP"), []byte("new"))
	return nil
}

func (a *App) AddItemsToTrade(itemIDs []int, count int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if len(itemIDs) == 0 || count <= 0 {
		return fmt.Errorf("no items selected")
	}
	if count > len(itemIDs) {
		count = len(itemIDs)
	}
	for i := 0; i < count; i++ {
		a.ext.Send(g.Out.Id("PW_TRADE_ADDITEM"), encodeVL64Payload(itemIDs[i]))
	}
	return nil
}

func (a *App) RemoveItemFromTrade(itemID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_TRADE_REMOVE_ITEM"), encodeVL64Payload(itemID))
	return nil
}

func (a *App) RollDice(furniID string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	id := strings.TrimSpace(furniID)
	if id == "" {
		return fmt.Errorf("invalid dice ID")
	}
	a.ext.Send(g.Out.Id("PW_THROW_DICE"), []byte(id))
	return nil
}

func (a *App) CloseDice(furniID string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	id := strings.TrimSpace(furniID)
	if id == "" {
		return fmt.Errorf("invalid dice ID")
	}
	a.ext.Send(g.Out.Id("PW_DICE_OFF"), []byte(id))
	return nil
}

func (a *App) ToggleFurni(furniID string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	id := strings.TrimSpace(furniID)
	if id == "" {
		return fmt.Errorf("invalid furni ID")
	}
	a.ext.Send(g.Out.Id("PW_SETSTUFFDATA"), []byte(id))
	return nil
}

func (a *App) KickUser(username string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	u := strings.TrimSpace(username)
	if u == "" {
		return fmt.Errorf("username required")
	}
	a.ext.Send(g.Out.Id("PW_KICKPLAYER"), encodeB64StringPayload(u))
	return nil
}

func (a *App) BanUser(username string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	u := strings.TrimSpace(username)
	if u == "" {
		return fmt.Errorf("username required")
	}
	a.ext.Send(g.Out.Id("PW_ROOMBAN"), encodeB64StringPayload(u))
	return nil
}

func (a *App) RefreshBannedUsers() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_GET_BANNED_ROOM_USERS"))
	return nil
}

func (a *App) UnbanUser(userID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_UNBAN_ROOM_USER"), encodeVL64Payload(userID))
	return nil
}

func (a *App) AddWatchlistUser(name string) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, existing := range a.watchlist {
		if strings.EqualFold(existing, clean) {
			return
		}
	}
	a.watchlist = append(a.watchlist, clean)
}

func (a *App) RemoveWatchlistUser(name string) {
	clean := strings.TrimSpace(name)
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, 0, len(a.watchlist))
	for _, existing := range a.watchlist {
		if !strings.EqualFold(existing, clean) {
			out = append(out, existing)
		}
	}
	a.watchlist = out
}

// RefreshProfitFlips recomputes Bobba valuations and all cross-room profit flips
// (direct coin flips, 3-stand chains, and item-to-item swaps) on demand.
func (a *App) RefreshProfitFlips() SuiteState {
	return a.GetSuiteState()
}

func (a *App) saveArchivedFlipsAsync() {
	a.mu.RLock()
	path := a.archivedFlipsPath
	if path == "" {
		a.mu.RUnlock()
		return
	}
	keys := make([]string, 0, len(a.archivedFlips))
	for k := range a.archivedFlips {
		keys = append(keys, k)
	}
	a.mu.RUnlock()
	sort.Strings(keys)
	go func() {
		if b, err := json.MarshalIndent(keys, "", "  "); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	}()
}

// ArchiveFlip hides a flip from the active Profit Flips list (recoverable anytime).
func (a *App) ArchiveFlip(key string) SuiteState {
	clean := strings.TrimSpace(key)
	if clean != "" {
		a.mu.Lock()
		if a.archivedFlips == nil {
			a.archivedFlips = make(map[string]bool)
		}
		a.archivedFlips[clean] = true
		a.mu.Unlock()
		a.saveArchivedFlipsAsync()
	}
	return a.GetSuiteState()
}

// RestoreFlip pulls a previously archived flip back into the active Profit Flips list.
func (a *App) RestoreFlip(key string) SuiteState {
	clean := strings.TrimSpace(key)
	if clean != "" {
		a.mu.Lock()
		delete(a.archivedFlips, clean)
		a.mu.Unlock()
		a.saveArchivedFlipsAsync()
	}
	return a.GetSuiteState()
}

// RestoreAllArchivedFlips un-archives every archived flip.
func (a *App) RestoreAllArchivedFlips() SuiteState {
	a.mu.Lock()
	a.archivedFlips = make(map[string]bool)
	a.mu.Unlock()
	a.saveArchivedFlipsAsync()
	return a.GetSuiteState()
}

func (a *App) ClearMarketLog() {
	a.mu.Lock()
	a.marketRecords = nil
	a.mu.Unlock()
	a.saveMarketRecordsAsync()
}

func (a *App) ClearMessengerLog() {
	a.mu.Lock()
	a.messengerLog = nil
	a.mu.Unlock()
}

func (a *App) RefreshActivity() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_GET_FISH_TOKENS"))
	a.ext.Send(g.Out.Id("PW_GET_FISHING_ROD_LEVEL"))
	a.ext.Send(g.Out.Id("PW_GET_FARMING_TOKENS"))
	a.ext.Send(g.Out.Id("PW_GET_FARMING_LEVEL"))
	a.ext.Send(g.Out.Id("PW_GET_DERBY_LEADERBOARD"))
	return nil
}

func (a *App) RefreshTasks() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_GET_DAILY_TASKS"))
	return nil
}

func (a *App) ClaimDailyTask(taskID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_CLAIM_DAILY_TASK"), encodeVL64Payload(taskID))
	return nil
}
