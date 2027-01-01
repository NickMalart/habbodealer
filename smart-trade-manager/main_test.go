package main

import "testing"

func TestParseTradeItemsPacket(t *testing.T) {
	pkt := []byte("prefix\x02throne\x02meta\x02II0,0\x02throne\x02meta\x02II0,0\x02poster_gold\x02wall_1")
	items := parseTradeItemsPacket(pkt)
	if len(items) != 2 {
		t.Fatalf("expected 2 item types, got %+v", items)
	}
	if items[0].Name != "poster_gold" || items[0].Quantity != 1 {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].Name != "throne" || items[1].Quantity != 2 {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
}

func TestPerSideItemAttributionAndStages(t *testing.T) {
	app := NewApp()
	app.mu.Lock()
	defer app.mu.Unlock()

	app.active = true
	app.partnerName = "Alice"
	app.stage = PhaseOpen

	// We add 2 thrones
	app.applyTradeItemsLocked([]TradeItem{{Name: "throne", Quantity: 2}}, true)
	if len(app.ourItems) != 1 || app.ourItems[0].Quantity != 2 || len(app.partnerItems) != 0 {
		t.Fatalf("expected 2 thrones on our side, got our=%+v partner=%+v", app.ourItems, app.partnerItems)
	}

	// Partner adds 1 hc_sofa
	app.applyTradeItemsLocked([]TradeItem{{Name: "hc_sofa", Quantity: 1}, {Name: "throne", Quantity: 2}}, false)
	if len(app.ourItems) != 1 || app.ourItems[0].Name != "throne" || len(app.partnerItems) != 1 || app.partnerItems[0].Name != "hc_sofa" {
		t.Fatalf("expected throne=ours, hc_sofa=partner, got our=%+v partner=%+v", app.ourItems, app.partnerItems)
	}

	// Stage transitions
	app.partnerAccepted = true
	app.evaluateStageLocked()
	if app.stage != PhaseAccepting {
		t.Fatalf("expected PhaseAccepting, got %q", app.stage)
	}

	app.ourAccepted = true
	app.evaluateStageLocked()
	if !app.bothAccepted || app.stage != PhaseBothAccepted {
		t.Fatalf("expected PhaseBothAccepted, got %q (both=%t)", app.stage, app.bothAccepted)
	}

	app.confirmPhase = true
	app.evaluateStageLocked()
	if app.stage != PhaseConfirming {
		t.Fatalf("expected PhaseConfirming, got %q", app.stage)
	}
}

func TestOurAddedPayloadsTracking(t *testing.T) {
	app := NewApp()
	app.mu.Lock()
	defer app.mu.Unlock()

	app.recordOurAddedPayloadLocked([]byte("1001"))
	app.recordOurAddedPayloadLocked([]byte("1002"))
	app.recordOurAddedPayloadLocked([]byte("1001"))
	if len(app.ourAddedPayloads) != 3 {
		t.Fatalf("expected 3 payloads, got %d", len(app.ourAddedPayloads))
	}

	app.removeOurAddedPayloadLocked([]byte("1001"))
	if len(app.ourAddedPayloads) != 2 {
		t.Fatalf("expected 2 payloads after remove, got %d", len(app.ourAddedPayloads))
	}
	if string(app.ourAddedPayloads[0]) != "1001" || string(app.ourAddedPayloads[1]) != "1002" {
		t.Fatalf("unexpected remaining payloads: %q, %q", app.ourAddedPayloads[0], app.ourAddedPayloads[1])
	}

	app.resetTradeLocked(PhaseClosed)
	if len(app.ourAddedPayloads) != 0 {
		t.Fatalf("expected payloads cleared on reset, got %d", len(app.ourAddedPayloads))
	}
}
