package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMarketShareBundleRoundTrip(t *testing.T) {
	src := NewApp(nil)
	src.mu.Lock()
	src.marketRecords = []MarketOfferRecord{
		{
			Key: "100:1:1", RoomID: 100, RoomName: "Rare Market", RoomOwner: "Dubbo",
			Stock: 2, ClassName: "rare_beehive_bulb*1035", Name: "Old Wrong Name",
			PriceNum: 50, PriceText: "50c (1x 50c)", ExchangeIsCoin: true,
		},
	}
	src.bobbaCache["jinn lamp"] = BobbaCacheEntry{
		ID: 851, Name: "Jinn Lamp", Found: true, Value: 65,
		Rel: "75c", Collection: "Catalogue Rares", FetchedAt: time.Now().Unix(),
	}
	src.archivedFlips["bobba_under|test|1|1|0|0"] = true
	src.tourRooms[100] = TourRoom{
		RoomID: 100, Name: "Rare Market", Owner: "Dubbo",
		Selected: true, StandsFound: 4, LastScanned: "17:00:00",
	}
	src.furniCatalog["rare_beehive_bulb*1035"] = FurniCatalogItem{
		ClassName: "rare_beehive_bulb*1035", Name: "Jinn Lamp", Kind: "Floor",
		ObjectID: "14453964", LastRoomID: 100, LastRoomName: "Rare Market",
	}
	src.mu.Unlock()

	bundle := src.buildMarketShareBundle()
	raw, err := json.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parseMarketShareBundle(raw)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	dst := NewApp(nil)
	dst.marketRecordsPath = filepath.Join(dir, "market_records.local.json")
	dst.bobbaCachePath = filepath.Join(dir, "bobba_cache.local.json")
	dst.archivedFlipsPath = filepath.Join(dir, "archived_flips.local.json")
	dst.roomTourPath = filepath.Join(dir, "room_tour.local.json")
	dst.furniCatalogPath = filepath.Join(dir, "furni_catalog.local.json")

	summary, err := dst.applyMarketShareBundle(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if summary.MarketCount != 1 || summary.BobbaCount != 1 || summary.TourRoomCount != 1 || summary.FurniCount != 1 || summary.ArchivedCount != 1 {
		t.Fatalf("unexpected bundle summary: %+v", summary)
	}

	st := dst.GetSuiteState()
	if len(st.Market) != 1 || st.Market[0].Name != "Jinn Lamp" || st.Market[0].BobbaValue != 65 {
		t.Fatalf("expected re-resolved Jinn Lamp with Bobba 65c, got: %+v", st.Market)
	}
	if len(st.MarketFlips) != 1 || st.MarketFlips[0].Kind != "bobba_under" || st.MarketFlips[0].ProfitCredits != 15 {
		t.Fatalf("expected bobba_under flip (+15c), got: %+v", st.MarketFlips)
	}
	if got := dst.GetBobbaValues(); got.Count != 1 || got.Items[0].Name != "Jinn Lamp" {
		t.Fatalf("unexpected Bobba values: %+v", got)
	}
	if tour := dst.GetTourState(); tour.TotalCount != 1 || tour.Rooms[0].RoomID != 100 {
		t.Fatalf("unexpected Tour state: %+v", tour)
	}

	if sf := dst.GetStallFinderState(); sf.TotalCount != 1 || sf.Items[0].ObjectID != "14453964" {
		t.Fatalf("unexpected Stall Finder state: %+v", sf)
	}

	// Verify all 5 local files were written to disk for persistence across restarts.
	for _, p := range []string{dst.marketRecordsPath, dst.bobbaCachePath, dst.archivedFlipsPath, dst.roomTourPath, dst.furniCatalogPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected persisted file %s: %v", p, err)
		}
	}
}

func TestParseMarketShareBundleRejectsInvalidFormat(t *testing.T) {
	if _, err := parseMarketShareBundle([]byte(`{"format":"something-else"}`)); err == nil {
		t.Fatal("expected error for wrong bundle format")
	}
}
