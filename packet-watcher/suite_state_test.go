package main

import (
	"testing"
	"time"

	g "xabbo.b7c.io/goearth"
)

func TestSuiteCurrenciesBansDerbyTasksAndMessenger(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()

	// 1. IN 11 CORE_CURRENCY_BALANCES (credits, habloons, stamps, fish, farming)
	var currPkt []byte
	for _, v := range []int{500, 120, 45, 300, 88} {
		currPkt = append(currPkt, encodeVL64(v)...)
	}
	app.capturePacket(g.In, 1, 11, "CORE_CURRENCY_BALANCES", currPkt, now)

	// 2. IN 943 USERS_BANNED_FROM_ROOM
	var banPkt []byte
	banPkt = append(banPkt, encodeVL64(1)...)
	banPkt = append(banPkt, encodeVL64(9911)...)
	banPkt = append(banPkt, []byte("ScammerBob\x02")...)
	app.capturePacket(g.In, 2, 943, "USERS_BANNED_FROM_ROOM", banPkt, now)

	// 3. Watchlist alert check
	app.AddWatchlistUser("Korupt")

	// 4. IN 1121 DERBY_LEADERBOARD + IN 1122 DERBY_TIMER_UPDATE
	var lbPkt []byte
	lbPkt = append(lbPkt, []byte("standard\x02")...)
	lbPkt = append(lbPkt, encodeVL64(1)...)
	lbPkt = append(lbPkt, encodeVL64(1)...)
	lbPkt = append(lbPkt, encodeVL64(1)...)
	lbPkt = append(lbPkt, encodeVL64(1)...)
	lbPkt = append(lbPkt, []byte("Dubbo\x02")...)
	lbPkt = append(lbPkt, []byte("420 pts\x02")...)
	lbPkt = append(lbPkt, encodeVL64(15)...)
	lbPkt = append(lbPkt, encodeVL64(2)...)
	app.capturePacket(g.In, 3, 1121, "DERBY_LEADERBOARD", lbPkt, now)
	app.capturePacket(g.In, 4, 1122, "DERBY_TIMER_UPDATE", []byte("04:32\x02"), now)

	// 5. IN 1200 HANDLEDAILYTASKS
	var taskPkt []byte
	taskPkt = append(taskPkt, encodeVL64(1)...)
	taskPkt = append(taskPkt, encodeVL64(77)...)
	taskPkt = append(taskPkt, []byte("catch_fish\x02")...)
	taskPkt = append(taskPkt, []byte("fishing\x02")...)
	taskPkt = append(taskPkt, encodeVL64(5)...)
	taskPkt = append(taskPkt, encodeVL64(3)...)
	taskPkt = append(taskPkt, encodeVL64(1)...)
	taskPkt = append(taskPkt, encodeVL64(3600)...)
	taskPkt = append(taskPkt, encodeVL64(0)...)
	app.capturePacket(g.In, 5, 1200, "HANDLEDAILYTASKS", taskPkt, now)

	// 6. IN 134 MESSENGER_MESSAGE
	var msgPkt []byte
	msgPkt = append(msgPkt, []byte("m1\x02")...)
	msgPkt = append(msgPkt, encodeVL64(227177)...)
	msgPkt = append(msgPkt, []byte("14:05\x02")...)
	msgPkt = append(msgPkt, []byte("hey come trade!\x02")...)
	app.capturePacket(g.In, 6, 134, "MESSENGER_MESSAGE", msgPkt, now)

	// 7. IN 90 DICE_VALUE populates RoomFurni dice
	app.capturePacket(g.In, 7, 90, "DICE_VALUE", []byte("100 3806"), now)

	st := app.GetSuiteState()
	if !st.Currencies.HasData || st.Currencies.Credits != 500 || st.Currencies.Habloons != 120 || st.Currencies.FishTokens != 300 {
		t.Fatalf("unexpected currencies: %+v", st.Currencies)
	}
	if len(st.Moderation.BannedUsers) != 1 || st.Moderation.BannedUsers[0].Username != "ScammerBob" {
		t.Fatalf("unexpected banned users: %+v", st.Moderation.BannedUsers)
	}
	if len(st.Messenger) != 1 || st.Messenger[0].Text != "hey come trade!" {
		t.Fatalf("unexpected messenger log: %+v", st.Messenger)
	}
	if st.DiceCount != 1 || len(st.RoomFurni) != 1 || st.RoomFurni[0].DiceFace != 6 {
		t.Fatalf("unexpected room furni/dice: %+v", st.RoomFurni)
	}
}

func TestParseKeystoneActiveObjects32(t *testing.T) {
	str02 := func(s string) []byte { return append([]byte(s), 0x02) }
	var pkt []byte
	pkt = append(pkt, encodeVL64(2)...) // 2 objects

	// Object 1: divider_silo2 with 0 walkingSurfaceTiles + HMM
	pkt = append(pkt, str02("2147418112")...)
	pkt = append(pkt, encodeVL64(229890)...) // ownerID
	pkt = append(pkt, str02("divider_silo2")...)
	pkt = append(pkt, encodeVL64(7)...) // x
	pkt = append(pkt, encodeVL64(5)...) // y
	pkt = append(pkt, encodeVL64(1)...) // dimX
	pkt = append(pkt, encodeVL64(1)...) // dimY
	pkt = append(pkt, encodeVL64(2)...) // dir
	pkt = append(pkt, str02("0.0")...)
	pkt = append(pkt, str02("")...)
	pkt = append(pkt, str02("")...)
	pkt = append(pkt, encodeVL64(0)...)  // extra
	pkt = append(pkt, encodeVL64(0)...)  // walkingSurfaceCandidate
	pkt = append(pkt, encodeVL64(0)...)  // tileCount
	pkt = append(pkt, str02("1")...)     // stuffdata
	pkt = append(pkt, encodeVL64(0)...)  // propsType (H)
	pkt = append(pkt, encodeVL64(-1)...) // expire (M)
	pkt = append(pkt, encodeVL64(-1)...) // accountBindExpiry (M)

	// Object 2: sofachair_silo with 1 walkingSurfaceTile (5, 6, "1.0") + HMM
	pkt = append(pkt, str02("2147418113")...)
	pkt = append(pkt, encodeVL64(229890)...)
	pkt = append(pkt, str02("sofachair_silo")...)
	pkt = append(pkt, encodeVL64(5)...)
	pkt = append(pkt, encodeVL64(6)...)
	pkt = append(pkt, encodeVL64(1)...)
	pkt = append(pkt, encodeVL64(1)...)
	pkt = append(pkt, encodeVL64(4)...)
	pkt = append(pkt, str02("0.0")...)
	pkt = append(pkt, str02("")...)
	pkt = append(pkt, str02("")...)
	pkt = append(pkt, encodeVL64(0)...)
	pkt = append(pkt, encodeVL64(1)...) // walkingSurfaceCandidate=1
	pkt = append(pkt, encodeVL64(1)...) // tileCount=1
	pkt = append(pkt, encodeVL64(5)...)
	pkt = append(pkt, encodeVL64(6)...)
	pkt = append(pkt, str02("1.0")...)
	pkt = append(pkt, str02("0")...) // stuffdata
	pkt = append(pkt, encodeVL64(0)...)
	pkt = append(pkt, encodeVL64(-1)...)
	pkt = append(pkt, encodeVL64(-1)...)

	items := parseActiveObjectsList(pkt)
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2: %+v", len(items), items)
	}
	if items[0].ID != "2147418112" || items[0].ClassName != "divider_silo2" || items[0].Name != "Screen" || items[0].State != "1" {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].ID != "2147418113" || items[1].ClassName != "sofachair_silo" || items[1].Name == "" || items[1].State != "0" {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
}

func TestMarketStandRecorderWithFlatInfo(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()
	str02 := func(s string) []byte { return append([]byte(s), 0x02) }

	// 1. IN 54 FLATINFO: ableMove=0, door=0, flatId=445566, owner="Uniclo", marker="", name="Rare Shop"
	var flatPkt []byte
	flatPkt = append(flatPkt, encodeVL64(0)...)
	flatPkt = append(flatPkt, encodeVL64(0)...)
	flatPkt = append(flatPkt, encodeVL64(445566)...)
	flatPkt = append(flatPkt, str02("Uniclo")...)
	flatPkt = append(flatPkt, str02("")...)
	flatPkt = append(flatPkt, str02("Rare Shop")...)
	flatPkt = append(flatPkt, str02("cheap rares")...)
	app.capturePacket(g.In, 1, 54, "FLATINFO", flatPkt, now)

	// 2. Real live IN 1260 OPEN_MARKET payload ("DISC 4 BULK", 7 mushroom items @ 1x CF_1_coin_bronze)
	liveMarket := []byte(
		"kZcHHHDISC 4 BULK\x02" +
			"SA`IDNHPLs\x02mushroom_table\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"auHNHRFs\x02mushroom_cboard\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"aOKNHRJs\x02mushroom_basket\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"bOKNHRIs\x02mushroom_lamp\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"cOKNHSJs\x02mushroom_stool\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"`PKNHPKi\x02mushroom_wlamp\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02" +
			"aPKNHPKs\x02mushroom_duck\x020,0,0\x021,1\x02\x02ICF_1_coin_bronze\x02I0,0,0\x02",
	)
	app.capturePacket(g.In, 2, 1260, "OPEN_MARKET", liveMarket, now)

	st := app.GetSuiteState()
	if st.CurrentRoom.ID != 445566 || st.CurrentRoom.Name != "Rare Shop" || st.CurrentRoom.Owner != "Uniclo" {
		t.Fatalf("unexpected current room: %+v", st.CurrentRoom)
	}
	if len(st.Market) != 7 {
		t.Fatalf("got %d market records, want 7: %+v", len(st.Market), st.Market)
	}
	rec := st.Market[0]
	if rec.Name != "Mushroom Table" || rec.Stock != 48 || rec.PriceNum != 1 || rec.RoomID != 445566 || rec.StallName != "DISC 4 BULK" {
		t.Fatalf("unexpected market record[0]: %+v", rec)
	}
	if st.Market[5].Name != "Mushroom Wall Lamp" || st.Market[5].Kind != "Wall" {
		t.Fatalf("unexpected wall market record[5]: %+v", st.Market[5])
	}
}

func TestMarketArbitrageAndSpreadFlips(t *testing.T) {
	records := []MarketOfferRecord{
		// Room 100: selling Red Dragon for 1x 50c goldbar (50c)
		{
			RoomID: 100, RoomName: "Cheap Shop", RoomOwner: "Alice", Stock: 2,
			ClassName: "rare_dragonlamp", Name: "Rare Dragonlamp", ColorRaw: "#ff0000", ColorHex: "#ff0000",
			PriceNum: 50, PriceText: "50c (1x 50c)", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		// Room 100 (SAME room!): buying Red Dragon for 100c -> MUST BE IGNORED (same room)
		{
			RoomID: 100, RoomName: "Cheap Shop", RoomOwner: "Alice", Stock: 5,
			ClassName: "CF_100_coin", IsCoinOffer: true, OfferCoinValue: 100,
			ExchangeIsCoin: false, ExchangeClass: "rare_dragonlamp", ExchangeColorRaw: "#ff0000", ExchangeQty: 1,
		},
		// Room 200 (DIFFERENT room!): buying Red Dragon for 100c -> +50c FLIP!
		{
			RoomID: 200, RoomName: "Buyer Room", RoomOwner: "Bob", Stock: 5,
			ClassName: "CF_100_coin", IsCoinOffer: true, OfferCoinValue: 100,
			ExchangeIsCoin: false, ExchangeClass: "rare_dragonlamp", ExchangeColorRaw: "#ff0000", ExchangeQty: 1,
		},
		// Room 300 (DIFFERENT room!): selling Red Dragon for 80c -> 30c DEAL spread vs Room 100!
		{
			RoomID: 300, RoomName: "Expensive Shop", RoomOwner: "Carol", Stock: 1,
			ClassName: "rare_dragonlamp", Name: "Rare Dragonlamp", ColorRaw: "#ff0000", ColorHex: "#ff0000",
			PriceNum: 80, PriceText: "80c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		// Room 400: selling TEAL Dragon for 1150c -> different color, must NOT match Red Dragon!
		{
			RoomID: 400, RoomName: "Teal Shop", RoomOwner: "Dave", Stock: 1,
			ClassName: "rare_dragonlamp", Name: "Rare Dragonlamp", ColorRaw: "#00aa99", ColorHex: "#00aa99",
			PriceNum: 1150, PriceText: "1150c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
	}

	flips := computeMarketFlips(records)
	if len(flips) != 3 {
		t.Fatalf("got %d flips, want 3 (real cross-room buy->sell arbitrage only, no seller-vs-seller spreads): %+v", len(flips), flips)
	}
	if flips[0].Kind != "arbitrage" || flips[0].ProfitCredits != 50 || flips[0].BuyRoomID != 100 || flips[0].SellRoomID != 200 {
		t.Fatalf("unexpected best arbitrage flip[0]: %+v", flips[0])
	}
	for _, f := range flips {
		if f.Kind != "arbitrage" {
			t.Fatalf("only real arbitrage flips should be returned: %+v", f)
		}
		if f.BuyRoomID == f.SellRoomID {
			t.Fatalf("same-room flip should never be suggested: %+v", f)
		}
		if f.BuyRoomID == 400 || f.SellRoomID == 400 {
			t.Fatalf("different color (teal dragon in room 400) should not match red dragon: %+v", f)
		}
	}
}

func TestBobbaValueEnrichmentAndSnipe(t *testing.T) {
	app := NewApp(nil)
	app.mu.Lock()
	app.bobbaCache["fire dragon lamp"] = BobbaCacheEntry{
		Name:      "Fire Dragon Lamp",
		Found:     true,
		Value:     235,
		FetchedAt: time.Now().Unix(),
	}
	app.marketRecords = []MarketOfferRecord{
		{
			Key: "166434:1:1", RoomID: 166434, RoomName: "Cool Shop", RoomOwner: "mertinop",
			Stock: 4, ClassName: "rare_dragonlamp*0", Name: "Fire Dragon Lamp",
			PriceNum: 220, PriceText: "220c (2x 10c + 4x 50c)", ExchangeIsCoin: true,
		},
	}
	app.mu.Unlock()

	st := app.GetSuiteState()
	if st.BobbaCached != 1 {
		t.Fatalf("unexpected bobba status: cached=%d", st.BobbaCached)
	}
	if len(st.Market) != 1 || st.Market[0].BobbaValue != 235 || st.Market[0].BobbaDiff != 15 {
		t.Fatalf("unexpected bobba enrichment: %+v", st.Market)
	}
	if len(st.MarketFlips) != 1 || st.MarketFlips[0].Kind != "bobba_under" || st.MarketFlips[0].ProfitCredits != 15 || st.MarketFlips[0].SellPrice != 235 {
		t.Fatalf("expected 1 bobba_under flip with +15c below Bobba 235c, got: %+v", st.MarketFlips)
	}
}

func TestFlatResultsAndRoomTourList(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()

	// Classic Shockwave IN 55 FLAT_RESULTS (\r lines, \t cols)
	payload := []byte("166434\tCOOL SHOP\tmertinop\topen\t127.0.0.1\t40001\t12\t25\tRares & Furni\r999001\tOld Forgotten Shop\tOldPlayer\topen\t127.0.0.1\t40001\t0\t25\tCheap rares\r999002\tLocked Vault\tAdmin\tpassword\t127.0.0.1\t40001\t0\t25\tPrivate\r")
	app.capturePacket(g.In, 1, 55, "FLAT_RESULTS", payload, now)

	ts := app.GetTourState()
	if ts.TotalCount != 3 || ts.SelectedCnt != 2 {
		t.Fatalf("got total=%d selected=%d, want total=3 selected=2 (open rooms auto-selected, password room unselected)", ts.TotalCount, ts.SelectedCnt)
	}

	// Add manual room and remove locked room
	if err := app.AddTourRoomManual(777123, "My Custom Shop"); err != nil {
		t.Fatal(err)
	}
	app.RemoveTourRoom(999002)
	app.SetTourRoomSelected(166434, false)

	ts = app.GetTourState()
	if ts.TotalCount != 3 || ts.SelectedCnt != 2 {
		t.Fatalf("after add/remove/unselect: total=%d selected=%d, want 3 / 2", ts.TotalCount, ts.SelectedCnt)
	}
}

func TestCompareMarketListsDetectsDropsIncreasesNewAndRemoved(t *testing.T) {
	oldList := []MarketOfferRecord{
		{ClassName: "rare_dragonlamp*0", Name: "Fire Dragon Lamp", ColorRaw: "#ff0000", PriceNum: 250, PriceText: "250c", ExchangeIsCoin: true, RoomID: 1, RoomName: "Shop A"},
		{ClassName: "club_sofa", Name: "Club sofa", ColorRaw: "", PriceNum: 40, PriceText: "40c", ExchangeIsCoin: true, RoomID: 1, RoomName: "Shop A"},
		{ClassName: "old_item", Name: "Old Item", ColorRaw: "", PriceNum: 10, PriceText: "10c", ExchangeIsCoin: true, RoomID: 1, RoomName: "Shop A"},
	}
	newList := []MarketOfferRecord{
		{ClassName: "rare_dragonlamp*0", Name: "Fire Dragon Lamp", ColorRaw: "#ff0000", PriceNum: 220, PriceText: "220c", ExchangeIsCoin: true, RoomID: 2, RoomName: "Shop B"},
		{ClassName: "club_sofa", Name: "Club sofa", ColorRaw: "", PriceNum: 55, PriceText: "55c", ExchangeIsCoin: true, RoomID: 2, RoomName: "Shop B"},
		{ClassName: "new_rare", Name: "New Rare", ColorRaw: "", PriceNum: 90, PriceText: "90c", ExchangeIsCoin: true, RoomID: 2, RoomName: "Shop B"},
	}

	rows := compareMarketLists(oldList, newList)
	if len(rows) != 4 {
		t.Fatalf("got %d compare rows, want 4: %+v", len(rows), rows)
	}
	if rows[0].Status != "dropped" || rows[0].Diff != -30 || rows[0].ItemName != "Fire Dragon Lamp" {
		t.Fatalf("expected Fire Dragon Lamp dropped -30c first, got: %+v", rows[0])
	}
	if rows[1].Status != "increased" || rows[1].Diff != 15 || rows[1].ItemName != "Club sofa" {
		t.Fatalf("expected Club sofa increased +15c second, got: %+v", rows[1])
	}
}

func TestMultiRequirementSwapExcludedFromSingleItemChains(t *testing.T) {
	records := []MarketOfferRecord{
		// Room 10: selling Vanilla ICM for 20c
		{
			RoomID: 10, RoomName: "Mula Shop", Stock: 5,
			ClassName: "rare_icecream*0", Name: "Vanilla Ice Cream Machine",
			PriceNum: 20, PriceText: "20c (1x 20c)", ExchangeIsCoin: true,
		},
		// Room 20: Sky Dragon Lamp requiring BOTH Vanilla ICM + Holo-girl (2 requirements!)
		{
			RoomID: 20, RoomName: "Rofl Market", Stock: 1,
			ClassName: "rare_dragonlamp*5", Name: "Sky Dragon Lamp",
			PriceText: "1x Vanilla Ice Cream Machine + 1x Holo-girl",
			ExchangeIsCoin: false, ExchangeClass: "rare_icecream*0", ExchangeQty: 1, ExchangeReqCount: 2,
		},
		// Room 30: buying Sky Dragon Lamp for 25c
		{
			RoomID: 30, RoomName: "AutoMart", Stock: 5,
			ClassName: "CF_20_coin_gold", IsCoinOffer: true, OfferCoinValue: 25,
			ExchangeIsCoin: false, ExchangeClass: "rare_dragonlamp*5", ExchangeQty: 1,
		},
	}
	flips := computeMarketFlips(records)
	if len(flips) != 0 {
		t.Fatalf("multi-requirement swap (ICM + Holo-girl) should NOT create a fake 1-item chain flip, got: %+v", flips)
	}
}

func TestItemToItemChainAndSwapFlips(t *testing.T) {
	records := []MarketOfferRecord{
		// Room 10: Sells Club sofa for 30c
		{
			RoomID: 10, RoomName: "HC Shop", Stock: 2,
			ClassName: "club_sofa", Name: "Club sofa", ColorRaw: "",
			PriceNum: 30, PriceText: "30c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		// Room 20: Swaps 1x Club sofa -> 1x Gold Tiger
		{
			RoomID: 20, RoomName: "Swap Room", Stock: 1,
			ClassName: "rare_tiger", Name: "Rare Gold Tiger", ColorRaw: "",
			PriceText: "1x Club sofa", IsCoinOffer: false, ExchangeIsCoin: false,
			ExchangeClass: "club_sofa", ExchangeColorRaw: "", ExchangeQty: 1,
		},
		// Room 30: Buys Gold Tiger for 50c
		{
			RoomID: 30, RoomName: "Tiger Buyer", Stock: 3,
			ClassName: "cf_50_goldbar", IsCoinOffer: true, OfferCoinValue: 50,
			ExchangeIsCoin: false, ExchangeClass: "rare_tiger", ExchangeColorRaw: "", ExchangeQty: 1,
		},
	}

	flips := computeMarketFlips(records)
	if len(flips) != 1 || flips[0].Kind != "chain" || flips[0].ProfitCredits != 20 || flips[0].BuyRoomID != 10 || flips[0].SellRoomID != 30 {
		t.Fatalf("expected 1 chain flip (+20c, room 10 -> 20 -> 30), got: %+v", flips)
	}
}

func TestChangeTrickBuyStandAndSplitBuyAndSnipeAndShopSpread(t *testing.T) {
	records := []MarketOfferRecord{
		// 1. Change-trick buy-stand: pays 50c bar for 10c change + 1x Water Garden (= 40c net)
		{
			RoomID: 101, RoomName: "Cheap Room", Stock: 2,
			ClassName: "water_garden", Name: "Water Garden",
			PriceNum: 30, PriceText: "30c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 102, RoomName: "Change Buyer", Stock: 3,
			ClassName: "cf_50_goldbar", IsCoinOffer: true, OfferCoinValue: 50,
			PriceText: "10c (1x 10c) + 1x Water Garden", ExchangeIsCoin: false,
			ExchangeClass: "cf_10_coin_gold", ExchangeQty: 1, ExchangeReqCount: 2,
		},
		// 2. Floor snipe + Own shop spread on Dragon Egg (3 sellers: 15c, 25c, 30c + buy-stand at 20c)
		{
			RoomID: 201, RoomName: "Old Room", Stock: 2,
			ClassName: "spyro", Name: "Dragon Egg",
			PriceNum: 15, PriceText: "15c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 202, RoomName: "Mid Shop", Stock: 4,
			ClassName: "spyro", Name: "Dragon Egg",
			PriceNum: 25, PriceText: "25c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 203, RoomName: "High Shop", Stock: 4,
			ClassName: "spyro", Name: "Dragon Egg",
			PriceNum: 30, PriceText: "30c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 204, RoomName: "Egg Buyer", Stock: 5,
			ClassName: "cf_20_sack", IsCoinOffer: true, OfferCoinValue: 20,
			PriceText: "1x Dragon Egg", ExchangeIsCoin: false,
			ExchangeClass: "spyro", ExchangeQty: 1,
		},
		// 3. Own shop spread on Holo-girl (buy-stand 20c, sellers at 35c & 40c)
		{
			RoomID: 301, RoomName: "Holo Seller 1", Stock: 2,
			ClassName: "redhologram", Name: "Holo-girl",
			PriceNum: 35, PriceText: "35c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 302, RoomName: "Holo Seller 2", Stock: 2,
			ClassName: "redhologram", Name: "Holo-girl",
			PriceNum: 40, PriceText: "40c", IsCoinOffer: false, ExchangeIsCoin: true,
		},
		{
			RoomID: 303, RoomName: "Holo Buyer", Stock: 5,
			ClassName: "cf_20_sack", IsCoinOffer: true, OfferCoinValue: 20,
			PriceText: "1x Holo-girl", ExchangeIsCoin: false,
			ExchangeClass: "redhologram", ExchangeQty: 1,
		},
	}

	flips := computeMarketFlips(records)
	var foundChangeArb, foundSnipe, foundShop bool
	for _, f := range flips {
		if f.Kind == "arbitrage" && f.ClassName == "water_garden" && f.ProfitCredits == 10 && f.TotalProfit == 20 && f.MaxRepeats == 2 {
			foundChangeArb = true
		}
		if f.Kind == "market_snipe" && f.ClassName == "spyro" && f.ProfitCredits == 10 && f.HasLiquidExit && f.BuyStandBest == 20 {
			foundSnipe = true
		}
		if f.Kind == "shop_spread" && f.ClassName == "redhologram" && f.BuyPrice == 22 && f.SellPrice == 34 && f.ProfitCredits == 12 {
			foundShop = true
		}
	}
	if !foundChangeArb {
		t.Fatalf("expected change-trick arbitrage (+10c, total +20c) on water_garden, got: %+v", flips)
	}
	if !foundSnipe {
		t.Fatalf("expected floor snipe (+10c below 2nd cheapest) on spyro, got: %+v", flips)
	}
	if !foundShop {
		t.Fatalf("expected own shop spread (bid 22c, sell 34c, +12c) on redhologram, got: %+v", flips)
	}
}
