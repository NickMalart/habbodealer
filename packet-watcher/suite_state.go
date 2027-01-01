package main

import (
	"fmt"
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
	BobbaValue       int    `json:"bobbaValue"`
	BobbaDiff        int    `json:"bobbaDiff"`
	BobbaDiffPct     int    `json:"bobbaDiffPct"`
	EffectiveCost    int    `json:"effectiveCost"`
}

// MarketFlip represents a cross-room arbitrage opportunity:
// Buy in BuyRoom for BuyPrice, sell in SellRoom for SellPrice (or compare cheapest vs highest seller).
type MarketFlip struct {
	Kind          string `json:"kind"` // "arbitrage" (buy stand > sell stand) or "spread" (cheap seller vs expensive seller)
	ItemName      string `json:"itemName"`
	ClassName     string `json:"className"`
	ColorHex      string `json:"colorHex"`
	ProfitCredits int    `json:"profitCredits"`
	BuyPrice      int    `json:"buyPrice"`
	BuyPriceText  string `json:"buyPriceText"`
	BuyStock      int    `json:"buyStock"`
	BuyRoomID     int    `json:"buyRoomId"`
	BuyRoomName   string `json:"buyRoomName"`
	BuyRoomOwner  string `json:"buyRoomOwner"`
	BuyStallName  string `json:"buyStallName"`
	SellPrice     int    `json:"sellPrice"`
	SellPriceText string `json:"sellPriceText"`
	SellStock     int    `json:"sellStock"`
	SellRoomID    int    `json:"sellRoomId"`
	SellRoomName  string `json:"sellRoomName"`
	SellRoomOwner string `json:"sellRoomOwner"`
	SellStallName string `json:"sellStallName"`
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
	BobbaConfigured  bool                `json:"bobbaConfigured"`
	BobbaAutoLookup  bool                `json:"bobbaAutoLookup"`
	BobbaRateLimited bool                `json:"bobbaRateLimited"`
	BobbaCached      int                 `json:"bobbaCached"`
	BobbaPending     int                 `json:"bobbaPending"`
	Messenger        []MessengerEntry    `json:"messenger"`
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
			if it.IsMarketStall {
				hasStalls = true
			}
		}
		autoScan := a.autoScanStalls && !a.tourRunning
		myGen := a.scanGen
		a.mu.Unlock()

		if hasStalls && autoScan && a.ext != nil {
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
			if len(cols) >= 5 && cols[0] != "" {
				a.roomFurni["w:"+cols[0]] = RoomFurniItem{
					ID:        cols[0],
					Kind:      "Wall",
					ClassName: cols[1],
					Name:      formatFurniClassName(cols[1]),
					State:     cols[4],
				}
			}
		}
		a.mu.Unlock()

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
								a.mu.Unlock()
							}
						}
					}
				}
			}
		}

	// --- Marketplace & Stalls ---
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
			for _, o := range offers {
				o.Timestamp = ts
				o.RoomID = room.ID
				o.RoomName = room.Name
				o.RoomOwner = room.Owner
				o.StallID = stallID
				o.StallName = signText
				o.Key = fmt.Sprintf("%d:%d:%d", room.ID, stallID, o.OfferID)
				a.upsertMarketRecordLocked(o)
			}
			a.mu.Unlock()
			for _, o := range offers {
				if o.Name != "" && !o.IsCoinOffer {
					a.enqueueBobbaLookup(o.Name, false)
				}
				if o.ExchangeClass != "" && !o.ExchangeIsCoin {
					a.enqueueBobbaLookup(formatFurniClassName(o.ExchangeClass), false)
				}
			}
			a.saveMarketRecordsAsync()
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

	// Enrich recorded market offers with cached Bobba.me guide values
	for i := range market {
		rec := &market[i]
		if !rec.IsCoinOffer {
			if entry, ok := a.lookupBobbaValueLocked(rec.Name); ok {
				rec.BobbaValue = entry.Value
			}
		}
		if rec.ExchangeIsCoin && rec.PriceNum > 0 {
			rec.EffectiveCost = rec.PriceNum
		} else if !rec.ExchangeIsCoin && rec.ExchangeClass != "" && rec.ExchangeQty > 0 {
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
	for _, e := range a.bobbaCache {
		if e.Found {
			bobbaCached++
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
		Market:          market,
		MarketFlips:     computeMarketFlips(market),
		RoomStallCount:  stallCount,
		AutoScanStalls:  a.autoScanStalls,
		ScanningStalls:  a.scanningStalls,
		ScanStatusText:  a.scanStatusText,
		BobbaConfigured:  a.bobbaAPIKey != "",
		BobbaAutoLookup:  a.bobbaAutoLookup,
		BobbaRateLimited: a.bobbaRateLimited,
		BobbaCached:      bobbaCached,
		BobbaPending:     len(a.bobbaPending),
		Messenger:        messenger,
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

func computeMarketFlips(records []MarketOfferRecord) []MarketFlip {
	type itemKey struct {
		cls   string
		color string
	}
	sellOffers := make(map[itemKey][]MarketOfferRecord) // stands selling item for coins
	buyOffers := make(map[itemKey][]MarketOfferRecord)  // stands paying coins for item

	for _, r := range records {
		if r.RoomID <= 0 || r.Stock <= 0 {
			continue
		}
		if !r.IsCoinOffer && r.ExchangeIsCoin && r.PriceNum > 0 {
			k := itemKey{cls: strings.ToLower(r.ClassName), color: normalizeColorKey(r.ColorRaw)}
			sellOffers[k] = append(sellOffers[k], r)
		} else if r.IsCoinOffer && !r.ExchangeIsCoin && r.ExchangeClass != "" && r.ExchangeQty > 0 && r.OfferCoinValue > 0 {
			k := itemKey{cls: strings.ToLower(r.ExchangeClass), color: normalizeColorKey(r.ExchangeColorRaw)}
			buyOffers[k] = append(buyOffers[k], r)
		}
	}

	var flips []MarketFlip

	// Direct arbitrage ONLY: buy from a sell-stand in Room A, sell into a buy-stand in a DIFFERENT Room B.
	// (Bobba.me guide values are shown as a reference gauge in Market Watcher, not as a guaranteed buyer.)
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
					BuyPrice:      s.PriceNum,
					BuyPriceText:  s.PriceText,
					BuyStock:      s.Stock,
					BuyRoomID:     s.RoomID,
					BuyRoomName:   s.RoomName,
					BuyRoomOwner:  s.RoomOwner,
					BuyStallName:  s.StallName,
					SellPrice:     sellPayout,
					SellPriceText: fmt.Sprintf("%dc", sellPayout),
					SellStock:     b.Stock,
					SellRoomID:    b.RoomID,
					SellRoomName:  b.RoomName,
					SellRoomOwner: b.RoomOwner,
					SellStallName: b.StallName,
				})
			}
		}
	}

	sort.Slice(flips, func(i, j int) bool {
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
	}, cur, true
}

func (a *App) GoToRoom(roomID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if roomID <= 0 {
		return fmt.Errorf("invalid room ID: %d", roomID)
	}
	a.ext.Send(g.Out.Id("PW_TRYFLAT"), []byte(fmt.Sprintf("%d/", roomID)))
	go func() {
		time.Sleep(150 * time.Millisecond)
		if a.ext != nil {
			a.ext.Send(g.Out.Id("PW_GOTOFLAT"), []byte(strconv.Itoa(roomID)))
		}
	}()
	return nil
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
