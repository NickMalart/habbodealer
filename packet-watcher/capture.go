package main

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	g "xabbo.b7c.io/goearth"
)

const (
	maxCapturedPayloadBytes = 64 * 1024
	previewInputBytes       = 256
	previewMaxRunes         = 240
)

// PacketSummary is the lightweight row sent to the frontend while polling.
type PacketSummary struct {
	ID           uint64 `json:"id"`
	Sequence     int    `json:"sequence"`
	Timestamp    string `json:"timestamp"`
	Direction    string `json:"direction"`
	Header       uint16 `json:"header"`
	Name         string `json:"name"`
	Size         int    `json:"size"`
	CapturedSize int    `json:"capturedSize"`
	Preview      string `json:"preview"`
	Truncated    bool   `json:"truncated"`
}

// PacketDetails contains the exact captured bytes in decoded, text, and hex-dump forms.
type PacketDetails struct {
	Summary PacketSummary `json:"summary"`
	Decoded PacketDecoded `json:"decoded"`
	Raw     string        `json:"raw"`
	Hex     string        `json:"hex"`
}

type capturedPacket struct {
	summary PacketSummary
	data    []byte
}

func (a *App) handlePacket(e *g.Intercept) {
	defer recoverAndReport("handlePacket")
	if e == nil || e.Packet == nil {
		return
	}
	a.capturePacket(e.Dir(), e.Sequence(), e.Packet.Header.Value, e.Name(), e.Packet.Data, time.Now())

	// Silently suppress the in-game OPEN_MARKET(1260) popup ONLY for stalls currently
	// being auto-scanned by ScanRoomStalls (manual clicks open normally).
	if e.Dir() == g.In && e.Packet.Header.Value == 1260 {
		if stallID, _, ok := readVL64(e.Packet.Data, 0); ok {
			a.mu.RLock()
			silent := a.silentScanStalls[stallID]
			a.mu.RUnlock()
			if silent {
				e.Block()
			}
		}
	}

	// Silently suppress background FLATINFO(54) replies from ScanRoomIDRange so they
	// don't flood the Habbo client's navigator/room-transition state.
	if e.Dir() == g.In && e.Packet.Header.Value == 54 {
		if _, p1, ok1 := readVL64(e.Packet.Data, 0); ok1 {
			if _, p2, ok2 := readVL64(e.Packet.Data, p1); ok2 {
				if flatID, _, ok3 := readVL64(e.Packet.Data, p2); ok3 && flatID > 0 {
					a.mu.Lock()
					isProbe := a.isProbedFlatLocked(flatID) && flatID != a.pendingGotoRoomID && flatID != a.lastGoRoomID
					a.mu.Unlock()
					if isProbe {
						e.Block()
					}
				}
			}
		}
	}
}

// capturePacket copies bytes before returning to G-Earth. It also updates live
// room state (users, chat/dice feed, trade state) even while packet capture is paused.
func (a *App) capturePacket(dir g.Direction, sequence int, header uint16, name string, data []byte, capturedAt time.Time) {
	a.observeRoomPacket(dir, header, data, capturedAt)
	a.observeSuitePacket(dir, header, data, capturedAt)
	a.observeTourPacket(dir, header, data, capturedAt)

	a.mu.RLock()
	paused := a.paused
	a.mu.RUnlock()
	if paused {
		return
	}

	capturedSize := len(data)
	if capturedSize > maxCapturedPayloadBytes {
		capturedSize = maxCapturedPayloadBytes
	}
	payload := make([]byte, capturedSize)
	copy(payload, data[:capturedSize])

	direction := dir.ShortString()
	if direction == "?" {
		direction = dir.String()
	}
	summary := PacketSummary{
		Sequence:     sequence,
		Timestamp:    capturedAt.Format("15:04:05.000"),
		Direction:    direction,
		Header:       header,
		Name:         resolvePacketName(direction, header, name),
		Size:         len(data),
		CapturedSize: capturedSize,
		Preview:      makePreview(payload),
		Truncated:    capturedSize != len(data),
	}
	packet := capturedPacket{summary: summary, data: payload}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.paused {
		return
	}

	packet.summary.ID = a.nextID
	a.nextID++
	a.totalCaptured++

	if len(a.history) < historyLimit {
		a.history = append(a.history, packet)
		return
	}
	a.history[a.overwrite] = packet
	a.overwrite = (a.overwrite + 1) % historyLimit
}

// GetPackets returns packets with IDs greater than afterID in capture order.
// An afterID of zero returns the currently retained history.
func (a *App) GetPackets(afterID uint64) []PacketSummary {
	a.mu.RLock()
	defer a.mu.RUnlock()

	packets := make([]PacketSummary, 0, len(a.history))
	if len(a.history) == 0 {
		return packets
	}

	start := 0
	if len(a.history) == historyLimit {
		start = a.overwrite
	}
	for i := 0; i < len(a.history); i++ {
		packet := a.history[(start+i)%len(a.history)]
		if afterID == 0 || packet.summary.ID > afterID {
			packets = append(packets, packet.summary)
		}
	}
	return packets
}

func (a *App) GetPacketDetails(id uint64) (PacketDetails, error) {
	a.mu.RLock()
	var summary PacketSummary
	var payload []byte
	found := false
	for _, packet := range a.history {
		if packet.summary.ID == id {
			summary = packet.summary
			payload = append([]byte(nil), packet.data...)
			found = true
			break
		}
	}
	a.mu.RUnlock()

	if !found {
		return PacketDetails{}, fmt.Errorf("packet %d is no longer in history", id)
	}
	return PacketDetails{
		Summary: summary,
		Decoded: decodePacket(summary, payload),
		Raw:     strings.ToValidUTF8(string(payload), "�"),
		Hex:     hex.Dump(payload),
	}, nil
}

func makePreview(data []byte) string {
	if len(data) > previewInputBytes {
		data = data[:previewInputBytes]
	}
	quoted := strconv.QuoteToGraphic(string(data))
	if len(quoted) >= 2 {
		quoted = quoted[1 : len(quoted)-1]
	}
	runes := []rune(quoted)
	if len(runes) > previewMaxRunes {
		return string(runes[:previewMaxRunes]) + "…"
	}
	return quoted
}
