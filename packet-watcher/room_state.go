package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	g "xabbo.b7c.io/goearth"
	gencoding "xabbo.b7c.io/goearth/encoding"
)

const chatFeedLimit = 300

// RoomUser represents one entity currently in the room, parsed from USERS(28)/STATUS(34).
type RoomUser struct {
	ChatID   int    `json:"chatId"`
	TradeID  int    `json:"tradeId"`
	Username string `json:"username"`
	Kind     string `json:"kind"` // "user", "pet", "bot"
	Sex      string `json:"sex"`
	Motto    string `json:"motto"`
	Badge    string `json:"badge"`
	Title    string `json:"title"`
	Figure   string `json:"figure"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Z        string `json:"z"`
	LastSeen string `json:"lastSeen"`
}

// FeedEntry represents a decoded chat, whisper, shout, or dice roll event in the room.
type FeedEntry struct {
	ID        uint64 `json:"id"`
	Timestamp string `json:"timestamp"`
	Kind      string `json:"kind"` // "chat", "whisper", "shout", "dice", "system"
	Speaker   string `json:"speaker"`
	ChatID    int    `json:"chatId"`
	Text      string `json:"text"`
}

// TradeItemGroup represents one or more identical items offered in a trade.
type TradeItemGroup struct {
	Quantity   int    `json:"quantity"`
	Name       string `json:"name"`
	ClassName  string `json:"className"`
	Category   string `json:"category"`
	Kind       string `json:"kind"` // "Floor" or "Wall"
	ColorHex   string `json:"colorHex"`
	Restricted bool   `json:"restricted"`
	ItemIDs    []int  `json:"itemIds"`
}

// TradeOfferView holds one side of an active trade.
type TradeOfferView struct {
	UserID     int              `json:"userId"`
	Name       string           `json:"name"`
	Accepted   bool             `json:"accepted"`
	TotalItems int              `json:"totalItems"`
	Items      []TradeItemGroup `json:"items"`
}

// TradeState represents the live state of the current trade window.
type TradeState struct {
	Active      bool             `json:"active"`
	Status      string           `json:"status"`
	LastEvent   string           `json:"lastEvent"`
	UpdatedAt   string           `json:"updatedAt"`
	Offers      []TradeOfferView `json:"offers"`
	RawSnapshot string           `json:"rawSnapshot"`
}

// RoomState is the snapshot polled by the frontend for the Room, Chat/Dice, and Trade views.
type RoomState struct {
	Users     []RoomUser  `json:"users"`
	UserCount int         `json:"userCount"`
	ChatFeed  []FeedEntry `json:"chatFeed"`
	Trade     TradeState  `json:"trade"`
}

func (a *App) registerActionHeaders() {
	if a.ext == nil {
		return
	}
	h := a.ext.Headers()
	h.Add("PW_G_USRS", g.Header{Dir: g.Out, Value: 61})
	h.Add("PW_GETSPACENODEUSERS", g.Header{Dir: g.Out, Value: 154})
	h.Add("PW_CHAT", g.Header{Dir: g.Out, Value: 52})
	h.Add("PW_SHOUT", g.Header{Dir: g.Out, Value: 55})
	h.Add("PW_WHISPER", g.Header{Dir: g.Out, Value: 56})
	h.Add("PW_TRADE_UNACCEPT", g.Header{Dir: g.Out, Value: 68})
	h.Add("PW_TRADE_ACCEPT", g.Header{Dir: g.Out, Value: 69})
	h.Add("PW_TRADE_CLOSE", g.Header{Dir: g.Out, Value: 70})
	h.Add("PW_TRADE_OPEN", g.Header{Dir: g.Out, Value: 71})
	h.Add("PW_WAVE", g.Header{Dir: g.Out, Value: 94})
	h.Add("PW_TRADE_CONFIRM", g.Header{Dir: g.Out, Value: 402})
	h.Add("PW_ORIGINS_FURNI_STALLS", g.Header{Dir: g.Out, Value: 1307})
}

func encodeVL64Payload(v int) []byte {
	buf := make([]byte, gencoding.VL64EncodeLen(v))
	gencoding.VL64Encode(buf, v)
	return buf
}

func encodeB64StringPayload(s string) []byte {
	buf := make([]byte, 2+len(s))
	gencoding.B64Encode(buf[:2], len(s))
	copy(buf[2:], s)
	return buf
}

// observeRoomPacket updates live room users, chat/dice feed, and trade state
// regardless of whether packet table capture is paused.
func (a *App) observeRoomPacket(dir g.Direction, header uint16, data []byte, at time.Time) {
	if dir != g.In {
		return
	}
	ts := at.Format("15:04:05")

	switch header {
	case 5: // USER_OBJECT (self account ID + username)
		if uid, p1, ok1 := readVL64(data, 0); ok1 {
			if uname, _, ok2 := readShockwaveInString(data, p1); ok2 && strings.TrimSpace(uname) != "" {
				a.mu.Lock()
				a.selfAccountID = uid
				a.selfUsername = strings.TrimSpace(uname)
				a.mu.Unlock()
			}
		}

	case 28, 154: // USERS / SPACENODEUSERS
		users := parseRoomUsersPayload(data, ts)
		if len(users) == 0 {
			return
		}
		a.mu.Lock()
		for _, u := range users {
			a.roomUsers[u.ChatID] = u
		}
		a.checkWatchlistOnUsersLocked(users, ts)
		a.mu.Unlock()

	case 29: // LOGOUT (user left room)
		raw := strings.TrimSpace(string(data))
		chatID, err := strconv.Atoi(raw)
		if err != nil {
			return
		}
		a.mu.Lock()
		if u, ok := a.roomUsers[chatID]; ok {
			delete(a.roomUsers, chatID)
			a.appendFeedLocked(ts, "system", u.Username, chatID, "left the room")
		}
		a.mu.Unlock()

	case 33: // ROOM_READY (entered new room)
		a.mu.Lock()
		a.roomUsers = make(map[int]RoomUser)
		a.tradeState = TradeState{Status: "No active trade"}
		a.appendFeedLocked(ts, "system", "Room", -1, "Entered new room — user list cleared")
		a.mu.Unlock()

	case 34: // STATUS (avatar position updates)
		raw := strings.ToValidUTF8(string(data), "")
		lines := strings.Split(raw, "\r")
		a.mu.Lock()
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, " ", 3)
			if len(parts) < 2 {
				continue
			}
			chatID, err := strconv.Atoi(parts[0])
			if err != nil {
				continue
			}
			u, exists := a.roomUsers[chatID]
			if !exists {
				continue
			}
			coords := strings.Split(parts[1], ",")
			if len(coords) >= 3 {
				if x, err := strconv.Atoi(coords[0]); err == nil {
					u.X = x
				}
				if y, err := strconv.Atoi(coords[1]); err == nil {
					u.Y = y
				}
				u.Z = coords[2]
				u.LastSeen = ts
				a.roomUsers[chatID] = u
			}
		}
		a.mu.Unlock()

	case 24, 25, 26: // CHAT, WHISPER, SHOUT
		chatID, pos, ok := readVL64(data, 0)
		if !ok {
			return
		}
		msg, _, ok := readShockwaveInString(data, pos)
		if !ok {
			msg = strings.ToValidUTF8(string(data[pos:]), "")
		}
		kind := map[uint16]string{24: "chat", 25: "whisper", 26: "shout"}[header]
		a.mu.Lock()
		speaker := fmt.Sprintf("#%d", chatID)
		if u, ok := a.roomUsers[chatID]; ok && u.Username != "" {
			speaker = u.Username
		}
		a.appendFeedLocked(ts, kind, speaker, chatID, msg)
		a.mu.Unlock()

	case 90: // DICE_VALUE
		fields, summary, ok := decodeDiceValue(data)
		text := summary
		if !ok {
			text = "Dice update: " + strings.TrimSpace(strings.TrimSuffix(strings.ToValidUTF8(string(data), ""), "\x02"))
		} else if len(fields) > 0 && text == "" {
			text = fields[0].Value
		}
		a.mu.Lock()
		a.appendFeedLocked(ts, "dice", "Dice", -1, text)
		a.mu.Unlock()

	case 104: // TRADE_OPEN (trader1Id, canTrade1, trader2Id, canTrade2)
		a.mu.Lock()
		offers := []TradeOfferView{}
		if u1, p1, ok1 := readVL64(data, 0); ok1 {
			if _, p2, ok2 := readVL64(data, p1); ok2 {
				if u2, _, ok3 := readVL64(data, p2); ok3 {
					offers = []TradeOfferView{
						{UserID: u1, Name: a.resolveTraderNameLocked(u1)},
						{UserID: u2, Name: a.resolveTraderNameLocked(u2)},
					}
				}
			}
		}
		a.tradeState = TradeState{
			Active:    true,
			Status:    "Trade Open",
			LastEvent: "Trade window opened",
			UpdatedAt: ts,
			Offers:    offers,
		}
		a.mu.Unlock()

	case 105: // TRADE_ALREADY_OPEN
		a.mu.Lock()
		a.tradeState.LastEvent = "Target is already in a trade"
		a.tradeState.UpdatedAt = ts
		a.appendFeedLocked(ts, "system", "Trade", -1, "Trade refused: target is already in a trade")
		a.mu.Unlock()

	case 108: // TRADE_ITEMS
		a.mu.Lock()
		offers := a.parseTradeOffersLocked(data)
		a.tradeState.Active = true
		a.tradeState.Status = "Negotiating"
		a.tradeState.LastEvent = "Trade offers updated"
		a.tradeState.UpdatedAt = ts
		a.tradeState.Offers = offers
		a.tradeState.RawSnapshot = strings.TrimSpace(strings.ToValidUTF8(string(data), ""))
		a.mu.Unlock()

	case 109: // TRADE_ACCEPT (userId, accepted)
		a.mu.Lock()
		a.tradeState.Active = true
		if uid, p1, ok1 := readVL64(data, 0); ok1 {
			if acc, _, ok2 := readVL64(data, p1); ok2 {
				accepted := acc != 0
				name := a.resolveTraderNameLocked(uid)
				for i := range a.tradeState.Offers {
					if a.tradeState.Offers[i].UserID == uid {
						a.tradeState.Offers[i].Accepted = accepted
						if a.tradeState.Offers[i].Name == "" {
							a.tradeState.Offers[i].Name = name
						}
					}
				}
				if accepted {
					a.tradeState.LastEvent = fmt.Sprintf("%s accepted", name)
				} else {
					a.tradeState.LastEvent = fmt.Sprintf("%s unaccepted", name)
				}
			}
		} else {
			a.tradeState.LastEvent = "A player toggled trade accept"
		}
		a.tradeState.UpdatedAt = ts
		a.mu.Unlock()

	case 111: // TRADE_CONFIRM
		a.mu.Lock()
		a.tradeState.Active = true
		a.tradeState.Status = "Waiting for Confirm"
		a.tradeState.LastEvent = "Both sides accepted — waiting for final confirm"
		a.tradeState.UpdatedAt = ts
		a.mu.Unlock()

	case 110: // TRADE_CLOSE
		a.mu.Lock()
		a.tradeState.Active = false
		a.tradeState.Status = "Closed"
		a.tradeState.LastEvent = "Trade closed / cancelled"
		a.tradeState.UpdatedAt = ts
		a.tradeState.Offers = nil
		a.tradeState.RawSnapshot = ""
		a.mu.Unlock()

	case 112: // TRADE_COMPLETED
		a.mu.Lock()
		a.tradeState.Active = false
		a.tradeState.Status = "Completed"
		a.tradeState.LastEvent = "Trade completed successfully"
		a.tradeState.UpdatedAt = ts
		a.tradeState.Offers = nil
		a.tradeState.RawSnapshot = ""
		a.appendFeedLocked(ts, "system", "Trade", -1, "Trade completed successfully")
		a.mu.Unlock()

	case 3581: // ITEM_NOT_TRADEABLE
		a.mu.Lock()
		a.tradeState.LastEvent = "Item is not tradeable"
		a.tradeState.UpdatedAt = ts
		a.appendFeedLocked(ts, "system", "Trade", -1, "Server: item is not tradeable")
		a.mu.Unlock()
	}
}

func (a *App) appendFeedLocked(ts, kind, speaker string, chatID int, text string) {
	a.nextFeedID++
	a.chatFeed = append(a.chatFeed, FeedEntry{
		ID:        a.nextFeedID,
		Timestamp: ts,
		Kind:      kind,
		Speaker:   speaker,
		ChatID:    chatID,
		Text:      text,
	})
	if len(a.chatFeed) > chatFeedLimit {
		a.chatFeed = a.chatFeed[len(a.chatFeed)-chatFeedLimit:]
	}
}

func parseRoomUsersPayload(payload []byte, ts string) []RoomUser {
	data := payload
	if len(data) >= 2 && data[0] == '@' && data[1] == '\\' {
		data = data[2:]
	}
	count, pos, ok := readVL64(data, 0)
	if !ok || count <= 0 || count > 500 {
		return nil
	}

	users := make([]RoomUser, 0, count)
	for i := 0; i < count; i++ {
		chatID, p1, ok := readVL64(data, pos)
		if !ok {
			return nil
		}
		tradeID, p2, ok := readVL64(data, p1)
		if !ok {
			return nil
		}
		name, p3, ok := readShockwaveInString(data, p2)
		if !ok {
			return nil
		}
		figure, p4, ok := readShockwaveInString(data, p3)
		if !ok {
			return nil
		}
		sex, p5, ok := readShockwaveInString(data, p4)
		if !ok {
			return nil
		}
		motto, p6, ok := readShockwaveInString(data, p5)
		if !ok {
			return nil
		}
		x, p7, ok := readVL64(data, p6)
		if !ok {
			return nil
		}
		y, p8, ok := readVL64(data, p7)
		if !ok {
			return nil
		}
		z, p9, ok := readShockwaveInString(data, p8)
		if !ok {
			return nil
		}
		_, p10, ok := readShockwaveInString(data, p9) // poolFigure
		if !ok {
			return nil
		}
		badge, p11, ok := readShockwaveInString(data, p10)
		if !ok {
			return nil
		}
		entityType, p12, ok := readVL64(data, p11)
		if !ok {
			return nil
		}
		pos = p12

		kind := "user"
		title := ""
		switch entityType {
		case 1:
			if _, pos, ok = readShockwaveInString(data, pos); !ok {
				return nil
			}
			if _, pos, ok = readShockwaveInString(data, pos); !ok {
				return nil
			}
			if _, pos, ok = readVL64(data, pos); !ok {
				return nil
			}
			if _, pos, ok = readVL64(data, pos); !ok {
				return nil
			}
			if _, pos, ok = readVL64(data, pos); !ok {
				return nil
			}
			var hasTitle int
			if hasTitle, pos, ok = readVL64(data, pos); !ok {
				return nil
			}
			if hasTitle != 0 {
				var tCode, tDisp string
				if tCode, pos, ok = readShockwaveInString(data, pos); !ok {
					return nil
				}
				if tDisp, pos, ok = readShockwaveInString(data, pos); !ok {
					return nil
				}
				if _, pos, ok = readVL64(data, pos); !ok {
					return nil
				}
				if _, pos, ok = readShockwaveInString(data, pos); !ok {
					return nil
				}
				title = tCode
				if tDisp != "" {
					title = tDisp
				}
			}
		case 2:
			kind = "pet"
		case 3, 4:
			kind = "bot"
			if _, pos, ok = readVL64(data, pos); !ok {
				return nil
			}
		}

		users = append(users, RoomUser{
			ChatID:   chatID,
			TradeID:  tradeID,
			Username: strings.TrimSpace(name),
			Kind:     kind,
			Sex:      strings.TrimSpace(sex),
			Motto:    strings.TrimSpace(motto),
			Badge:    strings.TrimSpace(badge),
			Title:    strings.TrimSpace(title),
			Figure:   strings.TrimSpace(figure),
			X:        x,
			Y:        y,
			Z:        strings.TrimSpace(z),
			LastSeen: ts,
		})
	}
	return users
}

func (a *App) resolveTraderNameLocked(accountID int) string {
	for _, u := range a.roomUsers {
		if u.TradeID == accountID && u.Username != "" {
			return u.Username
		}
	}
	if a.selfAccountID != 0 && a.selfAccountID == accountID && a.selfUsername != "" {
		return a.selfUsername
	}
	return fmt.Sprintf("Account #%d", accountID)
}

func (a *App) parseTradeOffersLocked(payload []byte) []TradeOfferView {
	if sides, _, _, ok := parseTradeItemsKeystone(payload); ok {
		offers := make([]TradeOfferView, 0, len(sides))
		for _, side := range sides {
			groupIndex := make(map[string]int)
			groups := make([]TradeItemGroup, 0, len(side.Items))
			for _, it := range side.Items {
				kind := "Wall"
				if strings.EqualFold(it.StripType, "s") {
					kind = "Floor"
				}
				key := fmt.Sprintf("%s|%s|%s|%t", it.ClassName, kind, it.Colors, it.Restricted)
				if idx, exists := groupIndex[key]; exists {
					groups[idx].Quantity++
					groups[idx].ItemIDs = append(groups[idx].ItemIDs, it.ItemID)
				} else {
					groupIndex[key] = len(groups)
					groups = append(groups, TradeItemGroup{
						Quantity:   1,
						Name:       it.DisplayName,
						ClassName:  it.ClassName,
						Category:   it.Category,
						Kind:       kind,
						ColorHex:   primaryFurniColor(it.Colors),
						Restricted: it.Restricted,
						ItemIDs:    []int{it.ItemID},
					})
				}
			}
			offers = append(offers, TradeOfferView{
				UserID:     side.UserID,
				Name:       a.resolveTraderNameLocked(side.UserID),
				Accepted:   false, // item changes reset accept state
				TotalItems: len(side.Items),
				Items:      groups,
			})
		}
		return offers
	}

	// Legacy text fallback
	raw := strings.ToValidUTF8(string(payload), "")
	sections := strings.Split(raw, "\r\x02")
	if len(sections) == 1 {
		sections = strings.Split(raw, "\x02")
	}
	var offers []TradeOfferView
	for _, sec := range sections {
		sec = strings.TrimSpace(sec)
		if sec == "" {
			continue
		}
		lines := strings.Split(sec, "\r")
		offer := TradeOfferView{}
		for li, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			cols := strings.Split(line, "\t")
			if li == 0 && len(cols) >= 2 {
				offer.Name = cols[0]
				offer.Accepted = cols[1] == "true" || cols[1] == "1"
			} else if len(cols) >= 5 {
				kind := "Wall"
				if strings.EqualFold(cols[2], "s") {
					kind = "Floor"
				}
				offer.TotalItems++
				offer.Items = append(offer.Items, TradeItemGroup{
					Quantity:  1,
					Name:      formatFurniClassName(cols[4]),
					ClassName: cols[4],
					Kind:      kind,
				})
			} else {
				offer.TotalItems++
				offer.Items = append(offer.Items, TradeItemGroup{
					Quantity: 1,
					Name:     strings.Join(cols, " | "),
				})
			}
		}
		if offer.Name != "" || len(offer.Items) > 0 {
			offers = append(offers, offer)
		}
	}
	return offers
}

// --- Wails-bound Room, Chat, and Trade Methods ---

func (a *App) GetRoomState() RoomState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	users := make([]RoomUser, 0, len(a.roomUsers))
	humanCount := 0
	for _, u := range a.roomUsers {
		users = append(users, u)
		if u.Kind == "user" {
			humanCount++
		}
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i].Kind != users[j].Kind {
			if users[i].Kind == "user" {
				return true
			}
			if users[j].Kind == "user" {
				return false
			}
		}
		if users[i].ChatID != users[j].ChatID {
			return users[i].ChatID < users[j].ChatID
		}
		return strings.ToLower(users[i].Username) < strings.ToLower(users[j].Username)
	})

	feed := make([]FeedEntry, len(a.chatFeed))
	copy(feed, a.chatFeed)

	trade := a.tradeState
	if trade.Status == "" {
		trade.Status = "No active trade"
	}
	return RoomState{
		Users:     users,
		UserCount: humanCount,
		ChatFeed:  feed,
		Trade:     trade,
	}
}

func (a *App) RefreshRoomUsers() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_G_USRS"))
	a.ext.Send(g.Out.Id("PW_GETSPACENODEUSERS"))
	return nil
}

func (a *App) OpenTrade(chatID int) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	if chatID < 0 {
		return fmt.Errorf("invalid user chat ID: %d", chatID)
	}
	a.ext.Send(g.Out.Id("PW_TRADE_OPEN"), encodeVL64Payload(chatID))
	return nil
}

func (a *App) SendRoomChat(mode string, target string, message string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	msg := strings.TrimSpace(message)
	if msg == "" {
		return fmt.Errorf("message cannot be empty")
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "chat", "":
		a.ext.Send(g.Out.Id("PW_CHAT"), encodeB64StringPayload(msg))
	case "shout":
		a.ext.Send(g.Out.Id("PW_SHOUT"), encodeB64StringPayload(msg))
	case "whisper":
		t := strings.TrimSpace(target)
		if t == "" {
			return fmt.Errorf("select a user to whisper")
		}
		a.ext.Send(g.Out.Id("PW_WHISPER"), encodeB64StringPayload(t+" "+msg))
	default:
		return fmt.Errorf("unknown chat mode: %s", mode)
	}
	return nil
}

func (a *App) SendWave() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.ext.Send(g.Out.Id("PW_WAVE"))
	return nil
}

func (a *App) TradeAction(action string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "accept":
		a.ext.Send(g.Out.Id("PW_TRADE_ACCEPT"))
	case "unaccept":
		a.ext.Send(g.Out.Id("PW_TRADE_UNACCEPT"))
	case "confirm":
		a.ext.Send(g.Out.Id("PW_TRADE_CONFIRM"))
	case "close":
		a.ext.Send(g.Out.Id("PW_TRADE_CLOSE"))
	default:
		return fmt.Errorf("unknown trade action: %s", action)
	}
	return nil
}

func (a *App) ClearChatFeed() {
	a.mu.Lock()
	a.chatFeed = nil
	a.mu.Unlock()
}
