package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	g "xabbo.b7c.io/goearth"
)

func TestCapturePacketCopiesPayloadAndMetadata(t *testing.T) {
	app := NewApp(nil)
	data := []byte{0x41, 0x00, 0x02, 0x42}
	capturedAt := time.Date(2027, 1, 1, 12, 30, 45, 123000000, time.UTC)

	app.capturePacket(g.In, 77, 1234, "TEST_IN", data, capturedAt)
	data[0] = 0x5a

	packets := app.GetPackets(0)
	if len(packets) != 1 {
		t.Fatalf("got %d packets, want 1", len(packets))
	}
	packet := packets[0]
	if packet.ID != 1 || packet.Sequence != 77 || packet.Direction != "in" {
		t.Fatalf("unexpected identity/direction: %+v", packet)
	}
	if packet.Header != 1234 || packet.Name != "TEST_IN" || packet.Size != 4 {
		t.Fatalf("unexpected header metadata: %+v", packet)
	}
	if packet.Timestamp != "12:30:45.123" {
		t.Fatalf("timestamp = %q", packet.Timestamp)
	}

	details, err := app.GetPacketDetails(packet.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal([]byte(details.Raw), []byte{0x41, 0x00, 0x02, 0x42}) {
		t.Fatalf("payload was not copied: %v", []byte(details.Raw))
	}
	if !strings.Contains(details.Hex, "41 00 02 42") {
		t.Fatalf("unexpected hex dump: %q", details.Hex)
	}
}

func TestGetPacketsAfterIDPauseAndClear(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()
	for i := 0; i < 3; i++ {
		app.capturePacket(g.Out, i, uint16(i+1), "TEST_OUT", []byte{byte(i)}, now)
	}

	packets := app.GetPackets(1)
	if len(packets) != 2 || packets[0].ID != 2 || packets[1].ID != 3 {
		t.Fatalf("unexpected packets after ID 1: %+v", packets)
	}

	status := app.ClearPackets()
	if status.Stored != 0 || status.TotalCaptured != 3 {
		t.Fatalf("unexpected clear status: %+v", status)
	}
	if packets := app.GetPackets(0); len(packets) != 0 {
		t.Fatalf("history not cleared: %+v", packets)
	}

	app.capturePacket(g.Out, 3, 4, "TEST_OUT", nil, now)
	if packets := app.GetPackets(3); len(packets) != 1 || packets[0].ID != 4 {
		t.Fatalf("IDs did not remain monotonic after clear: %+v", packets)
	}

	app.SetPaused(true)
	app.capturePacket(g.In, 4, 5, "PAUSED", []byte("hidden"), now)
	if status := app.GetStatus(); status.TotalCaptured != 4 || status.Stored != 1 {
		t.Fatalf("paused packet was captured: %+v", status)
	}
	app.SetPaused(false)
	app.capturePacket(g.In, 5, 6, "RESUMED", nil, now)
	if status := app.GetStatus(); status.TotalCaptured != 5 || status.Stored != 2 {
		t.Fatalf("capture did not resume: %+v", status)
	}
}

func TestHistoryLimitKeepsNewestPacketsInOrder(t *testing.T) {
	app := NewApp(nil)
	now := time.Now()
	for i := 0; i < historyLimit+5; i++ {
		app.capturePacket(g.Out, i, 1, "FLOOD", nil, now)
	}

	status := app.GetStatus()
	if status.Stored != historyLimit || status.TotalCaptured != historyLimit+5 {
		t.Fatalf("unexpected bounded status: %+v", status)
	}
	packets := app.GetPackets(0)
	if len(packets) != historyLimit || packets[0].ID != 6 || packets[len(packets)-1].ID != historyLimit+5 {
		t.Fatalf("wrong retained range: len=%d first=%+v last=%+v", len(packets), packets[0], packets[len(packets)-1])
	}
	recent := app.GetPackets(historyLimit + 3)
	if len(recent) != 2 || recent[0].ID != historyLimit+4 || recent[1].ID != historyLimit+5 {
		t.Fatalf("wrong recent packets: %+v", recent)
	}
}

func TestLargePayloadIsMarkedAndTruncated(t *testing.T) {
	app := NewApp(nil)
	data := bytes.Repeat([]byte{0x41}, maxCapturedPayloadBytes+17)
	app.capturePacket(g.In, 1, 9, "LARGE", data, time.Now())

	packet := app.GetPackets(0)[0]
	if !packet.Truncated || packet.Size != len(data) || packet.CapturedSize != maxCapturedPayloadBytes {
		t.Fatalf("unexpected truncation metadata: %+v", packet)
	}
	if len(app.history[0].data) != maxCapturedPayloadBytes {
		t.Fatalf("stored payload length = %d", len(app.history[0].data))
	}
}

func TestMakePreviewEscapesControlsAndTruncates(t *testing.T) {
	preview := makePreview([]byte("a\x00b\n"))
	if !strings.Contains(preview, `\x00`) || !strings.Contains(preview, `\n`) {
		t.Fatalf("control bytes were not escaped: %q", preview)
	}

	longPreview := makePreview(bytes.Repeat([]byte("a"), previewInputBytes))
	runes := []rune(longPreview)
	if len(runes) != previewMaxRunes+1 || !strings.HasSuffix(longPreview, "…") {
		t.Fatalf("preview was not safely truncated: len=%d suffix=%q", len(runes), longPreview)
	}
}

func TestMissingPacketDetailsReturnsError(t *testing.T) {
	app := NewApp(nil)
	if _, err := app.GetPacketDetails(999); err == nil {
		t.Fatal("expected an error for a missing packet")
	}
}
