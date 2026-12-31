package main

import (
	"path/filepath"
	"testing"
)

func TestDealerOpenConfigPersistenceAndSuppression(t *testing.T) {
	origPath := dealerOpenConfigPathOverride
	origEnabled := dealerAnnouncementsEnabled
	origBankerRedirect := bankerRedirectShoutEnabled
	origTradeSecs := tradeWindowSeconds
	origAnnounceSecs := dealerAnnounceSeconds
	origMuted := isMuted
	origFakeDice := fakeDiceTestingMode
	t.Cleanup(func() {
		dealerOpenConfigPathOverride = origPath
		dealerOpenMu.Lock()
		dealerAnnouncementsEnabled = origEnabled
		bankerRedirectShoutEnabled = origBankerRedirect
		tradeWindowSeconds = origTradeSecs
		dealerAnnounceSeconds = origAnnounceSecs
		dealerOpenMu.Unlock()
		isMuted = origMuted
		fakeDiceTestingMode = origFakeDice
	})

	dealerOpenConfigPathOverride = filepath.Join(t.TempDir(), "dealer_open_config.json")
	isMuted = false
	fakeDiceTestingMode = true

	a := &App{}
	// Both shouts should default to false
	if isDealerAnnouncementsEnabled() {
		t.Fatal("expected dealerAnnouncementsEnabled to default to false")
	}
	if isBankerRedirectShoutEnabled() {
		t.Fatal("expected bankerRedirectShoutEnabled to default to false")
	}

	saved := a.SaveDealerOpenConfig(false, 60, 90, true)
	if saved.Enabled || saved.TradeSeconds != 60 || saved.AnnounceSeconds != 90 || !saved.BankerRedirectShoutEnabled {
		t.Fatalf("unexpected saved config: %+v", saved)
	}
	if shouldAnnounceDealerOpen() {
		t.Fatal("expected shouldAnnounceDealerOpen() to be false when disabled")
	}
	if !isBankerRedirectShoutEnabled() {
		t.Fatal("expected isBankerRedirectShoutEnabled() to be true after saving true")
	}

	// Reset in-memory state, then reload from disk
	dealerOpenMu.Lock()
	dealerAnnouncementsEnabled = true
	bankerRedirectShoutEnabled = false
	tradeWindowSeconds = 45
	dealerAnnounceSeconds = 45
	dealerOpenMu.Unlock()

	a.loadDealerOpenConfig()
	reloaded := a.GetDealerOpenConfig()
	if reloaded.Enabled || reloaded.TradeSeconds != 60 || reloaded.AnnounceSeconds != 90 || !reloaded.BankerRedirectShoutEnabled {
		t.Fatalf("expected persisted config to reload as {false 60 90 true}, got %+v", reloaded)
	}
	if shouldAnnounceDealerOpen() {
		t.Fatal("expected shouldAnnounceDealerOpen() to remain false after reload")
	}
}

func TestStockedItemsSchemaStatementsIncludeCurrentColumns(t *testing.T) {
	got := stockedItemsSchemaStatements()
	if len(got) == 0 {
		t.Fatal("expected migration statements for stocked_items")
	}
	checks := []string{
		"ALTER TABLE stocked_items ADD COLUMN owner_key TEXT NOT NULL DEFAULT '';",
		"ALTER TABLE stocked_items ADD COLUMN canonical_name TEXT NOT NULL DEFAULT '';",
		"ALTER TABLE stocked_items ADD COLUMN display_name TEXT NOT NULL DEFAULT '';",
		"ALTER TABLE stocked_items ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;",
		"CREATE UNIQUE INDEX IF NOT EXISTS stocked_items_owner_raw_name_idx ON stocked_items (owner_key, raw_name);",
	}
	for _, want := range checks {
		found := false
		for _, stmt := range got {
			if stmt == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing stocked_items migration statement: %s\nstatements=%v", want, got)
		}
	}
}
