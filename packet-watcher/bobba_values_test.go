package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseBobbaValuesCSV(t *testing.T) {
	csvData := "\ufeff" + strings.Join([]string{
		`"Name","Price","NumericValue","Currency","ReleaseValue","Category","Subcategory","ID","URL","Source"`,
		`"1st Anniversary Trophy [Bronze]","8 Habloons","8","Habloons","8c","Funky Friday","","541","https://bobba.me/rare?id=541","live-rares JSON"`,
		`"Air to the Throne","30 Habloons","30","Habloons","N/A","Event Gifts","Jubilee of Colour","894","https://bobba.me/rare?id=894","live-rares JSON"`,
		`"Cool Club Sofa","150 Habloons","","Habloons","40c + 55 Pristine Snowflake","NPC","Chill Bill","1065","https://bobba.me/rare?id=1065","live-rares JSON"`,
		`"Unvalued Item","N/A","","Habloons","N/A","Event Gifts","","999","","live-rares JSON"`,
	}, "\r\n")

	payload, err := parseBobbaValuesCSV([]byte(csvData))
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.Rares) != 3 {
		t.Fatalf("got %d rares, want 3: %+v", len(payload.Rares), payload.Rares)
	}
	if payload.Rares[0].Name != "1st Anniversary Trophy [Bronze]" || *payload.Rares[0].Avg != 8 || payload.Rares[0].ID != 541 || payload.Rares[0].Rel != "8c" {
		t.Fatalf("unexpected first rare: %+v", payload.Rares[0])
	}
	if payload.Rares[1].Category != "Event Gifts" || payload.Rares[1].Subcategory != "Jubilee of Colour" || payload.Rares[1].Href != "https://bobba.me/rare?id=894" {
		t.Fatalf("unexpected second rare: %+v", payload.Rares[1])
	}
	if payload.Rares[2].Name != "Cool Club Sofa" || *payload.Rares[2].Avg != 150 {
		t.Fatalf("expected Price fallback for Cool Club Sofa, got: %+v", payload.Rares[2])
	}

	app := NewApp(nil)
	app.bobbaCachePath = filepath.Join(t.TempDir(), "bobba_cache.local.json")
	res, err := app.importBobbaValues(payload)
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 3 || res.Added != 3 || res.UpdatedCount != 0 || res.Unchanged != 0 || app.bobbaCache["cool club sofa"].Value != 150 {
		t.Fatalf("unexpected import result: %+v cache=%+v", res, app.bobbaCache["cool club sofa"])
	}

	// Re-importing with one unchanged price, one changed price, and one new item
	// should ONLY replace the changed item and preserve the unchanged item's original metadata.
	origEntry := app.bobbaCache["1st anniversary trophy [bronze]"]
	origEntry.LastUpdated = "2026-01-01"
	origEntry.FetchedAt = 12345
	app.bobbaCache["1st anniversary trophy [bronze]"] = origEntry

	csvData2 := strings.Join([]string{
		`"Name","Price","NumericValue","Currency","ReleaseValue","Category","Subcategory","ID","URL","Source"`,
		`"1st Anniversary Trophy [Bronze]","8 Habloons","8","Habloons","8c","New Category","","541","https://bobba.me/rare?id=541","live-rares JSON"`,
		`"Air to the Throne","45 Habloons","45","Habloons","N/A","Event Gifts","Jubilee of Colour","894","https://bobba.me/rare?id=894","live-rares JSON"`,
		`"Club Sofa","10 Habloons","10","Habloons","N/A","Habbo Club Gifts","","1","https://bobba.me/rare?id=1","live-rares JSON"`,
	}, "\r\n")
	payload2, err := parseBobbaValuesCSV([]byte(csvData2))
	if err != nil {
		t.Fatal(err)
	}
	res2, err := app.importBobbaValues(payload2)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Added != 1 || res2.UpdatedCount != 1 || res2.Unchanged != 1 {
		t.Fatalf("expected added=1 updated=1 unchanged=1, got %+v", res2)
	}
	afterUnchanged := app.bobbaCache["1st anniversary trophy [bronze]"]
	if afterUnchanged.Value != 8 || afterUnchanged.LastUpdated != "2026-01-01" || afterUnchanged.FetchedAt != 12345 || afterUnchanged.Collection != "Funky Friday" {
		t.Fatalf("unchanged item should NOT have been overwritten: %+v", afterUnchanged)
	}
	if app.bobbaCache["air to the throne"].Value != 45 {
		t.Fatalf("changed item should have updated to 45: %+v", app.bobbaCache["air to the throne"])
	}
	if app.bobbaCache["club sofa"].Value != 10 {
		t.Fatalf("new item should have been added: %+v", app.bobbaCache["club sofa"])
	}
	// Merged result should contain all 4 items (3 original + 1 newly added).
	if res2.Count != 4 || len(res2.Items) != 4 {
		t.Fatalf("expected 4 merged items, got count=%d len=%d", res2.Count, len(res2.Items))
	}

	// GetBobbaValues should return the full persisted set, and ClearBobbaValues should wipe memory and disk.
	saved := app.GetBobbaValues()
	if saved.Count != 4 || len(saved.Items) != 4 {
		t.Fatalf("GetBobbaValues got %d items, want 4", saved.Count)
	}
	if err := app.ClearBobbaValues(); err != nil {
		t.Fatal(err)
	}
	if cleared := app.GetBobbaValues(); cleared.Count != 0 {
		t.Fatalf("expected 0 items after ClearBobbaValues, got %d", cleared.Count)
	}
	if _, err := os.Stat(app.bobbaCachePath); !os.IsNotExist(err) {
		t.Fatalf("expected cache file to be removed, stat err = %v", err)
	}
}

func TestParseBobbaValuesPayload(t *testing.T) {
	payload, err := parseBobbaValuesPayload([]byte(`{
		"updated":"2026-12-30",
		"rares":[{"id":1079,"name":"Frostfire Dragon","avg":120,"rel":"75c","href":"rare?id=1079","category":"Catalogue Rares"}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if payload.Updated != "2026-12-30" || len(payload.Rares) != 1 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
	item := payload.Rares[0]
	if item.ID != 1079 || item.Name != "Frostfire Dragon" || item.Avg == nil || *item.Avg != 120 {
		t.Fatalf("unexpected rare: %+v", item)
	}
	if item.Rel != "75c" || item.Category != "Catalogue Rares" {
		t.Fatalf("release/category not preserved: %+v", item)
	}
	if _, err := parseBobbaValuesPayload([]byte(`{"updated":"x"}`)); err == nil {
		t.Fatal("expected an error for a missing rares array")
	}
	if _, err := parseBobbaValuesPayload([]byte(`{bad json`)); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestParseBobbaValuesEvaluationDetectsFirewall(t *testing.T) {
	if _, err := parseBobbaValuesEvaluation([]byte(`{"blocked":true}`)); !errors.Is(err, errBobbaFirewallBlocked) {
		t.Fatalf("expected firewall error, got %v", err)
	}
	payload, err := parseBobbaValuesEvaluation([]byte(`{"updated":"test","rares":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if payload.Updated != "test" || payload.Rares == nil {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestImportBobbaValuesPopulatesMarketCache(t *testing.T) {
	app := NewApp(nil)
	app.bobbaCachePath = filepath.Join(t.TempDir(), "bobba_cache.local.json")
	frostfireAvg := 120.0
	hammockAvg := 185.0
	zeroAvg := 0.0
	payload := bobbaValuesPayload{
		Updated: "2026-12-30",
		Rares: []BobbaValueItem{
			{ID: 1079, Name: "Frostfire Dragon", Avg: &frostfireAvg, Rel: "75c", Href: "rare?id=1079", Category: "Catalogue Rares"},
			{ID: 1078, Name: "Gold Christmas Tree", Avg: nil, Rel: "N/A"},
			{ID: 1066, Name: "Frozen Hammock", Avg: &hammockAvg, Rel: "50c + 75 Pristine Snowflake", Category: "NPC", Subcategory: "Chill Bill"},
			{ID: 9999, Name: "Frostfire Dragon", Avg: &hammockAvg},
			{ID: 1, Name: "Zero Value", Avg: &zeroAvg},
		},
	}
	result, err := app.importBobbaValues(payload)
	if err != nil {
		t.Fatal(err)
	}
	if result.Count != 2 || len(result.Items) != 2 {
		t.Fatalf("got count %d and %d items, want 2", result.Count, len(result.Items))
	}
	if result.Updated != "2026-12-30" {
		t.Fatalf("updated = %q", result.Updated)
	}
	entry, ok := app.bobbaCache["frostfire dragon"]
	if !ok || !entry.Found || entry.Value != 120 || entry.Collection != "Catalogue Rares" || entry.LastUpdated != "2026-12-30" {
		t.Fatalf("unexpected Frostfire cache entry: %+v", entry)
	}
	if entry := app.bobbaCache["frozen hammock"]; entry.Value != 185 {
		t.Fatalf("unexpected Hammock cache entry: %+v", entry)
	}
	if _, exists := app.bobbaCache["gold christmas tree"]; exists {
		t.Fatal("null avg item should not be imported")
	}
	if _, exists := app.bobbaCache["zero value"]; exists {
		t.Fatal("zero avg item should not be imported")
	}

	data, err := os.ReadFile(app.bobbaCachePath)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]BobbaCacheEntry
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved["frostfire dragon"].Value != 120 || saved["frozen hammock"].Value != 185 {
		t.Fatalf("cache was not persisted correctly: %+v", saved)
	}
}

func TestImportBobbaValuesRejectsEmptyValuedSet(t *testing.T) {
	app := NewApp(nil)
	zero := 0.0
	_, err := app.importBobbaValues(bobbaValuesPayload{Rares: []BobbaValueItem{
		{Name: "Unvalued", Avg: nil},
		{Name: "Zero", Avg: &zero},
	}})
	if err == nil || !strings.Contains(err.Error(), "no valued rares") {
		t.Fatalf("expected no-valued-rares error, got %v", err)
	}
}

func TestFindBobbaBrowserOverride(t *testing.T) {
	browser := filepath.Join(t.TempDir(), "browser.exe")
	if err := os.WriteFile(browser, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOBBA_BROWSER", browser)
	got, err := findBobbaBrowser()
	if err != nil {
		t.Fatal(err)
	}
	if got != browser {
		t.Fatalf("browser = %q, want %q", got, browser)
	}
}

func TestChooseCDPTargetPrefersBobbaPage(t *testing.T) {
	target, err := chooseCDPTarget([]cdpTarget{
		{Type: "page", URL: "about:blank", WebSocketDebuggerURL: "ws://blank"},
		{Type: "page", URL: "https://bobba.me/values?valued=1", WebSocketDebuggerURL: "ws://bobba"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if target.WebSocketDebuggerURL != "ws://bobba" {
		t.Fatalf("selected target = %+v", target)
	}
}

func TestBobbaValuesExpressionUsesEmbeddedDataset(t *testing.T) {
	for _, wanted := range []string{"#live-rares", "data.rares", "rare.avg", "rare.catName", "rare.subName", "unauthorized access", "blocked: true"} {
		if !strings.Contains(bobbaValuesExpression, wanted) {
			t.Fatalf("expression does not contain %q", wanted)
		}
	}
}

// TestScanBobbaValuesWithLocalBrowser is an opt-in end-to-end test. It uses a
// local page and a real browser, never contacts Bobba, and closes the browser it starts.
func TestScanBobbaValuesWithLocalBrowser(t *testing.T) {
	if os.Getenv("BOBBA_LIVE_TEST") == "" {
		t.Skip("set BOBBA_LIVE_TEST=1 and BOBBA_BROWSER to run the real-browser integration test")
	}
	if strings.TrimSpace(os.Getenv("BOBBA_BROWSER")) == "" {
		t.Fatal("BOBBA_BROWSER must point to Chrome, Edge, or Chromium for this test")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body>
			<script type="application/json" id="live-rares">{"updated":"local-test","rares":[
				{"id":1079,"name":"Frostfire Dragon","avg":120,"rel":"75c","href":"rare?id=1079","catName":"Catalogue Rares"},
				{"id":1078,"name":"Gold Christmas Tree","avg":null,"rel":"N/A"}
			]}</script>
		</body></html>`))
	}))
	defer server.Close()
	t.Setenv("BOBBA_VALUES_URL", server.URL)
	t.Setenv("BOBBA_BROWSER_PROFILE", t.TempDir())

	app := NewApp(nil)
	app.bobbaCachePath = filepath.Join(t.TempDir(), "bobba_cache.local.json")
	result, err := app.ScanBobbaValues()
	if err != nil {
		t.Fatal(err)
	}
	if result.Count != 1 || len(result.Items) != 1 {
		t.Fatalf("got count %d and %d items, want 1", result.Count, len(result.Items))
	}
	item := result.Items[0]
	if item.Name != "Frostfire Dragon" || item.Avg == nil || *item.Avg != 120 || item.Category != "Catalogue Rares" {
		t.Fatalf("unexpected imported item: %+v", item)
	}
	if entry := app.bobbaCache["frostfire dragon"]; !entry.Found || entry.Value != 120 {
		t.Fatalf("market cache was not updated: %+v", entry)
	}
}

// TestScanBobbaValuesDetectsFirewallWithLocalBrowser verifies that the screenshot's
// firewall page fails immediately instead of waiting for the normal 90-second timeout.
func TestScanBobbaValuesDetectsFirewallWithLocalBrowser(t *testing.T) {
	if os.Getenv("BOBBA_LIVE_TEST") == "" {
		t.Skip("set BOBBA_LIVE_TEST=1 and BOBBA_BROWSER to run the real-browser integration test")
	}
	if strings.TrimSpace(os.Getenv("BOBBA_BROWSER")) == "" {
		t.Fatal("BOBBA_BROWSER must point to Chrome, Edge, or Chromium for this test")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Unauthorized Access</title></head>
			<body>The firewall on this server is blocking your connection due to suspicious activity from your network.</body></html>`))
	}))
	defer server.Close()
	t.Setenv("BOBBA_VALUES_URL", server.URL)
	t.Setenv("BOBBA_BROWSER_PROFILE", t.TempDir())

	app := NewApp(nil)
	started := time.Now()
	_, err := app.ScanBobbaValues()
	if !errors.Is(err, errBobbaFirewallBlocked) {
		t.Fatalf("expected firewall error, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > 15*time.Second {
		t.Fatalf("firewall detection took too long: %v", elapsed)
	}
}
