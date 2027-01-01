package main

import (
	"testing"
)

func TestParseAndHandleOriginsFurniStalls1307(t *testing.T) {
	// Build a synthetic IN 1307 payload:
	// type="s", id=8528747, stalls=2, more=0, offerCount=1,
	// roomId=249513, room="Mega Market", owner="TinyNoob", wantsCount=1,
	// class="CF_50_goldbar", amount=4, color=""
	var p []byte
	p = append(p, []byte("s\x02")...)
	p = append(p, encodeVL64Payload(8528747)...)
	p = append(p, encodeVL64Payload(2)...)
	p = append(p, encodeVL64Payload(0)...)
	p = append(p, encodeVL64Payload(1)...)
	p = append(p, encodeVL64Payload(249513)...)
	p = append(p, []byte("Mega Market\x02")...)
	p = append(p, []byte("TinyNoob\x02")...)
	p = append(p, encodeVL64Payload(1)...)
	p = append(p, []byte("CF_50_goldbar\x02")...)
	p = append(p, encodeVL64Payload(4)...)
	p = append(p, []byte("\x02")...)

	resp, ok := parseOriginsFurniStalls1307(p)
	if !ok {
		t.Fatal("parseOriginsFurniStalls1307 returned ok=false")
	}
	if resp.Type != "s" || resp.ObjectID != 8528747 || resp.TotalStalls != 2 || len(resp.Offers) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	off := resp.Offers[0]
	if off.RoomID != 249513 || off.RoomName != "Mega Market" || off.Owner != "TinyNoob" || len(off.Wants) != 1 {
		t.Fatalf("unexpected offer: %+v", off)
	}

	app := NewApp(nil)
	app.mu.Lock()
	app.roomFurni["8528747"] = RoomFurniItem{
		ID: "8528747", Kind: "Floor", ClassName: "rare_dragonlamp*0", Name: "Fire Dragon Lamp",
	}
	app.bobbaCache["fire dragon lamp"] = BobbaCacheEntry{
		Name: "Fire Dragon Lamp", Found: true, Value: 235,
	}
	app.mu.Unlock()

	app.handleOriginsFurniStalls1307(p, "17:45:00")

	st := app.GetSuiteState()
	if len(st.Market) != 1 {
		t.Fatalf("expected 1 market record from IN 1307, got %d", len(st.Market))
	}
	if st.Market[0].Name != "Fire Dragon Lamp" || st.Market[0].PriceNum != 200 || st.Market[0].RoomID != 249513 {
		t.Fatalf("unexpected market record: %+v", st.Market[0])
	}
	if len(st.MarketFlips) != 1 || st.MarketFlips[0].Kind != "bobba_under" || st.MarketFlips[0].ProfitCredits != 35 {
		t.Fatalf("expected +35c bobba_under flip, got: %+v", st.MarketFlips)
	}
	if tour := app.GetTourState(); tour.TotalCount != 1 || tour.Rooms[0].RoomID != 249513 {
		t.Fatalf("expected seller room added to Room Tour, got: %+v", tour)
	}
}

func TestSanitizeFurniObjectIDAndCachedStalls(t *testing.T) {
	if got := sanitizeFurniObjectID("\x021015484\r\n"); got != "1015484" {
		t.Fatalf("expected 1015484, got %q", got)
	}

	app := NewApp(nil)
	app.mu.Lock()
	app.furniCatalog["edice"] = FurniCatalogItem{
		ClassName:    "edice",
		Name:         "Holo-dice",
		Kind:         "Floor",
		ObjectID:     "201981",
		LastRoomID:   4158,
		LastRoomName: "REAL DEAL TRADES",
	}
	app.marketRecords = []MarketOfferRecord{
		{
			Key:            "stall1307:78296:edice:0",
			Timestamp:      "18:11:05",
			RoomID:         78296,
			RoomName:       "Gigantic Store",
			RoomOwner:      "Joel!",
			Stock:          1,
			Kind:           "Floor",
			ClassName:      "edice",
			PriceText:      "5c (1x 5c)",
			PriceNum:       5,
			ExchangeIsCoin: true,
		},
		{
			Key:            "stall1307:210011:edice:1",
			Timestamp:      "18:11:05",
			RoomID:         210011,
			RoomName:       "lamboshop",
			RoomOwner:      "lambojimmy",
			Stock:          1,
			Kind:           "Floor",
			ClassName:      "edice",
			PriceText:      "3c (3x 1c)",
			PriceNum:       3,
			ExchangeIsCoin: true,
		},
	}
	app.mu.Unlock()

	sf := app.GetStallFinderState()
	res, ok := sf.Results["edice"]
	if !ok || !res.IsCached || res.TotalStalls != 2 || len(res.Offers) != 2 {
		t.Fatalf("expected 2 cached stalls for edice, got ok=%v res=%+v", ok, res)
	}
	if res.Offers[0].PriceNum != 3 {
		t.Fatalf("expected cheapest offer (3c) first, got %+v", res.Offers[0])
	}
	if len(sf.Items) != 1 || sf.Items[0].StallCount != 2 || sf.Items[0].LowestPrice != 3 || !sf.Items[0].StallCached {
		t.Fatalf("expected item row pre-populated with cached stats, got %+v", sf.Items)
	}

	// Simulate server replying 0 stalls for an off-room objectId — cached stalls should be preserved.
	var zero []byte
	zero = append(zero, []byte("s\x02")...)
	zero = append(zero, encodeVL64Payload(201981)...)
	zero = append(zero, encodeVL64Payload(0)...)
	zero = append(zero, encodeVL64Payload(0)...)
	zero = append(zero, encodeVL64Payload(0)...)
	app.handleOriginsFurniStalls1307(zero, "19:56:34")

	sf2 := app.GetStallFinderState()
	res2 := sf2.Results["edice"]
	if !res2.IsCached || len(res2.Offers) != 2 {
		t.Fatalf("expected off-room 0-stall reply to preserve cached offers, got %+v", res2)
	}
}
