package main

import (
	"encoding/hex"
	"testing"
	"time"

	g "xabbo.b7c.io/goearth"
)

func TestRoomStateTracksUsersLogoutStatusChatAndTrade(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()

	// 1. Capture Keystone USERS(28) with Korupt (chatID=4) and Habbohagen (chatID=6)
	usersPayload, err := hex.DecodeString("4a5041634173444b6f727570740268722d3137302d313036312e68642d3138302d313031342e63682d3233352d313236372e6c672d3237302d313331342e73682d3330302d313331342e68612d313031332d313236372e68652d313630312d312e66612d313230342d312e63612d313831302d31026d02546865204b696e67206f662044656e6d61726b20c2bb204d7c0250455344302e3002025832360249737464026372722e36320250414853464977656c636f6d655f63726577025b636f6c6f723d233333393930305d57656c636f6d6520437265775b2f636f6c6f725d024920025241625e654a486162626f686167656e0268722d3137302d313036312e68642d3138302d313031342e63682d3830392d313331302e6c672d3237302d313233392e73682d3330302d313231342e68612d313031312d313232302e66612d313230342d31026d02c2bb20466f756e646564206279204b6f7275707420c2bb0250455142302e3002024f424430310249737464026372722e3602504148535648484a504148524148")
	if err != nil {
		t.Fatal(err)
	}
	app.capturePacket(g.In, 1, 28, "USERS", usersPayload, now)

	rs := app.GetRoomState()
	if rs.UserCount != 2 || len(rs.Users) != 2 {
		t.Fatalf("got %d users (count=%d), want 2", len(rs.Users), rs.UserCount)
	}
	if rs.Users[0].Username != "Korupt" || rs.Users[0].ChatID != 4 {
		t.Fatalf("unexpected user[0]: %+v", rs.Users[0])
	}

	// 2. STATUS(34) updates Korupt's live position
	app.capturePacket(g.In, 2, 34, "STATUS", []byte("4 9,12,0.5,2,2 /mv 9,12,0.5\r"), now)
	rs = app.GetRoomState()
	if rs.Users[0].X != 9 || rs.Users[0].Y != 12 {
		t.Fatalf("position not updated: (%d,%d)", rs.Users[0].X, rs.Users[0].Y)
	}

	// 3. CHAT(24) resolves speaker name from roomUsers even while packet capture is paused
	app.SetPaused(true)
	chatPayload := append(encodeVL64(4), []byte("ready to roll!\x02")...)
	app.capturePacket(g.In, 3, 24, "CHAT", chatPayload, now)
	rs = app.GetRoomState()
	if len(rs.ChatFeed) != 1 || rs.ChatFeed[0].Speaker != "Korupt" || rs.ChatFeed[0].Text != "ready to roll!" {
		t.Fatalf("unexpected chat feed: %+v", rs.ChatFeed)
	}

	// 4. LOGOUT(29) removes Habbohagen (chatID=6)
	app.capturePacket(g.In, 4, 29, "LOGOUT", []byte("6"), now)
	rs = app.GetRoomState()
	if rs.UserCount != 1 || len(rs.Users) != 1 || rs.Users[0].Username != "Korupt" {
		t.Fatalf("expected only Korupt remaining, got: %+v", rs.Users)
	}

	// 5. TRADE_OPEN(104) & TRADE_ITEMS(108) update TradeState
	app.capturePacket(g.In, 5, 104, "TRADE_OPEN", nil, now)
	app.capturePacket(g.In, 6, 108, "TRADE_ITEMS", []byte("Korupt\ttrue\r101\t0\tS\t55\tthrone\r\x02Dubbo\tfalse\r"), now)
	rs = app.GetRoomState()
	if !rs.Trade.Active || len(rs.Trade.Offers) != 2 || rs.Trade.Offers[0].Name != "Korupt" || !rs.Trade.Offers[0].Accepted {
		t.Fatalf("unexpected trade state: %+v", rs.Trade)
	}

	// 6. ROOM_READY(33) clears room users
	app.capturePacket(g.In, 7, 33, "ROOM_READY", nil, now)
	rs = app.GetRoomState()
	if len(rs.Users) != 0 {
		t.Fatalf("expected empty room after ROOM_READY, got: %+v", rs.Users)
	}
}

func TestKeystoneTradeItemsAndAcceptDecoding(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()

	// Exact empty-both-sides payload from live Keystone capture: b@BN H `]@N H I
	emptyTrade := []byte("b@BNH`]@NHI")
	sides, rev, pos, ok := parseTradeItemsKeystone(emptyTrade)
	if !ok || pos != len(emptyTrade) || rev != 1 || len(sides) != 2 {
		t.Fatalf("empty trade parse failed: ok=%v pos=%d/%d rev=%d sides=%+v", ok, pos, len(emptyTrade), rev, sides)
	}

	// Exact 1-item payload from live Keystone capture (table_plasto_4leg*14)
	oneItemTrade := []byte("b@BNIo\\_PIs\x02k\\_PIXEAtable_plasto_4leg*14\x02#ffffff,#3CB4F0\x02JJtable\x02IH\x02SBRAZzGH`]@NHJ")
	sides, rev, pos, ok = parseTradeItemsKeystone(oneItemTrade)
	if !ok || pos != len(oneItemTrade) || rev != 2 || len(sides) != 2 {
		t.Fatalf("one-item trade parse failed: ok=%v pos=%d/%d rev=%d sides=%+v", ok, pos, len(oneItemTrade), rev, sides)
	}
	if len(sides[0].Items) != 1 || sides[0].Items[0].ClassName != "table_plasto_4leg*14" || sides[0].Items[0].Colors != "#ffffff,#3CB4F0" || sides[0].Items[0].Category != "table" {
		t.Fatalf("unexpected side 0 items: %+v", sides[0].Items)
	}
	if len(sides[1].Items) != 0 {
		t.Fatalf("expected 0 items on side 1, got %d", len(sides[1].Items))
	}

	// Seed roomUsers so account IDs resolve to real usernames in Trade Monitor
	app.mu.Lock()
	app.roomUsers[1] = RoomUser{ChatID: 1, TradeID: sides[0].UserID, Username: "Dubbo", Kind: "user"}
	app.roomUsers[2] = RoomUser{ChatID: 2, TradeID: sides[1].UserID, Username: "iArab", Kind: "user"}
	app.mu.Unlock()

	app.capturePacket(g.In, 10, 108, "TRADE_ITEMS", oneItemTrade, now)
	rs := app.GetRoomState()
	if len(rs.Trade.Offers) != 2 || rs.Trade.Offers[0].Name != "Dubbo" || rs.Trade.Offers[1].Name != "iArab" {
		t.Fatalf("unexpected trade offer names: %+v", rs.Trade.Offers)
	}
	if len(rs.Trade.Offers[0].Items) != 1 || rs.Trade.Offers[0].Items[0].Quantity != 1 || rs.Trade.Offers[0].Items[0].Name != "Table Plasto 4leg" || rs.Trade.Offers[0].Items[0].ColorHex != "#3CB4F0" {
		t.Fatalf("unexpected grouped item for Dubbo: %+v", rs.Trade.Offers[0].Items)
	}

	// TRADE_ACCEPT(109) for Dubbo (accepted=1)
	acceptPayload := append(encodeVL64(sides[0].UserID), encodeVL64(1)...)
	app.capturePacket(g.In, 11, 109, "TRADE_ACCEPT", acceptPayload, now)
	rs = app.GetRoomState()
	if !rs.Trade.Offers[0].Accepted || rs.Trade.Offers[1].Accepted {
		t.Fatalf("expected only Dubbo accepted, got: %+v", rs.Trade.Offers)
	}
}
