package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// MarketSnapshotMeta describes one saved market snapshot file on disk.
type MarketSnapshotMeta struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	CreatedAt string `json:"createdAt"`
	ItemCount int    `json:"itemCount"`
	RoomCount int    `json:"roomCount"`
}

type marketSnapshotFile struct {
	Meta          MarketSnapshotMeta  `json:"meta"`
	Records       []MarketOfferRecord `json:"records"`
	TourRooms     []TourRoom          `json:"tourRooms,omitempty"`
	Flips         []MarketFlip        `json:"flips,omitempty"`
	ArchivedFlips []string            `json:"archivedFlips,omitempty"`
}

// MarketCompareRow represents one difference between a saved snapshot and the current live market.
type MarketCompareRow struct {
	Status    string `json:"status"` // "dropped", "increased", "new", "removed"
	ItemName  string `json:"itemName"`
	ClassName string `json:"className"`
	ColorHex  string `json:"colorHex"`
	OldPrice  string `json:"oldPrice"`
	NewPrice  string `json:"newPrice"`
	Diff      int    `json:"diff"` // new - old (negative = cheaper now!)
	RoomID    int    `json:"roomId"`
	RoomName  string `json:"roomName"`
}

func (a *App) snapshotsDir() string {
	return filepath.Join(bobbaDataDir(), "market_snapshots")
}

func (a *App) buildFullSnapshotLocked(label string) (marketSnapshotFile, error) {
	records := make([]MarketOfferRecord, len(a.marketRecords))
	copy(records, a.marketRecords)

	tourRooms := make([]TourRoom, 0, len(a.tourRooms))
	for _, r := range a.tourRooms {
		tourRooms = append(tourRooms, r)
	}
	sort.Slice(tourRooms, func(i, j int) bool {
		return tourRooms[i].RoomID < tourRooms[j].RoomID
	})

	archived := make([]string, 0, len(a.archivedFlips))
	for k := range a.archivedFlips {
		archived = append(archived, k)
	}
	sort.Strings(archived)

	if len(records) == 0 && len(tourRooms) == 0 {
		return marketSnapshotFile{}, fmt.Errorf("no recorded market items or rooms to snapshot")
	}

	rooms := make(map[int]bool)
	for _, r := range records {
		if r.RoomID > 0 {
			rooms[r.RoomID] = true
		}
	}
	flips := computeMarketFlipsWithArchive(records, a.archivedFlips)

	now := time.Now()
	id := now.Format("2006-01-02_15-04-05")
	cleanLabel := strings.TrimSpace(label)
	if cleanLabel == "" {
		cleanLabel = now.Format("2006-01-02 15:04")
	}
	meta := MarketSnapshotMeta{
		ID:        id,
		Label:     cleanLabel,
		CreatedAt: now.Format("2006-01-02 15:04:05"),
		ItemCount: len(records),
		RoomCount: len(rooms),
	}
	return marketSnapshotFile{
		Meta:          meta,
		Records:       records,
		TourRooms:     tourRooms,
		Flips:         flips,
		ArchivedFlips: archived,
	}, nil
}

func (a *App) SaveMarketSnapshot(label string) (MarketSnapshotMeta, error) {
	a.mu.RLock()
	payload, err := a.buildFullSnapshotLocked(label)
	a.mu.RUnlock()
	if err != nil {
		return MarketSnapshotMeta{}, err
	}

	dir := a.snapshotsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return MarketSnapshotMeta{}, err
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return MarketSnapshotMeta{}, err
	}
	filePath := filepath.Join(dir, payload.Meta.ID+".json")
	if err := os.WriteFile(filePath, b, 0600); err != nil {
		return MarketSnapshotMeta{}, err
	}
	return payload.Meta, nil
}

// ArchiveAndClearMarket saves a backup snapshot of the current recorded market items
// before clearing the active list, so data is never accidentally lost.
func (a *App) ArchiveAndClearMarket() (MarketSnapshotMeta, error) {
	a.mu.RLock()
	hasItems := len(a.marketRecords) > 0
	a.mu.RUnlock()

	var meta MarketSnapshotMeta
	if hasItems {
		var err error
		meta, err = a.SaveMarketSnapshot("Archive " + time.Now().Format("2006-01-02 15:04"))
		if err != nil {
			return MarketSnapshotMeta{}, err
		}
	}
	a.ClearMarketLog()
	return meta, nil
}

func (a *App) ListMarketSnapshots() []MarketSnapshotMeta {
	dir := a.snapshotsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []MarketSnapshotMeta{}
	}
	out := make([]MarketSnapshotMeta, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, ent.Name()))
		if err != nil {
			continue
		}
		var snap marketSnapshotFile
		if json.Unmarshal(b, &snap) == nil && snap.Meta.ID != "" {
			out = append(out, snap.Meta)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID > out[j].ID // newest first
	})
	return out
}

func (a *App) readMarketSnapshotFile(id string) (marketSnapshotFile, error) {
	cleanID := filepath.Base(strings.TrimSpace(id))
	if cleanID == "" || cleanID == "." || cleanID == ".." {
		return marketSnapshotFile{}, fmt.Errorf("invalid snapshot ID")
	}
	b, err := os.ReadFile(filepath.Join(a.snapshotsDir(), cleanID+".json"))
	if err != nil {
		return marketSnapshotFile{}, err
	}
	var snap marketSnapshotFile
	if err := json.Unmarshal(b, &snap); err != nil {
		return marketSnapshotFile{}, err
	}
	return snap, nil
}

func (a *App) RestoreMarketSnapshot(id string) (int, error) {
	snap, err := a.readMarketSnapshotFile(id)
	if err != nil {
		return 0, err
	}
	a.mu.Lock()
	a.marketRecords = append([]MarketOfferRecord(nil), snap.Records...)
	hasTour := len(snap.TourRooms) > 0
	if hasTour {
		a.tourRooms = make(map[int]TourRoom, len(snap.TourRooms))
		for _, tr := range snap.TourRooms {
			a.tourRooms[tr.RoomID] = tr
		}
	}
	if snap.ArchivedFlips != nil {
		a.archivedFlips = make(map[string]bool, len(snap.ArchivedFlips))
		for _, k := range snap.ArchivedFlips {
			if strings.TrimSpace(k) != "" {
				a.archivedFlips[k] = true
			}
		}
	}
	a.mu.Unlock()
	a.saveMarketRecordsAsync()
	if hasTour {
		a.saveTourRoomsAsync()
	}
	if snap.ArchivedFlips != nil {
		a.saveArchivedFlipsAsync()
	}
	return len(snap.Records), nil
}

// ExportMarketSnapshot opens a native Save dialog to export either the selected
// snapshot (when id != "") or the current live market records as a shareable JSON file.
func (a *App) ExportMarketSnapshot(id string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("window context not ready")
	}

	var payload marketSnapshotFile
	defaultName := "market_snapshot_" + time.Now().Format("2006-01-02_15-04-05") + ".json"

	if strings.TrimSpace(id) != "" {
		snap, err := a.readMarketSnapshotFile(id)
		if err != nil {
			return "", err
		}
		payload = snap
		defaultName = "market_snapshot_" + snap.Meta.ID + ".json"
	} else {
		a.mu.RLock()
		snap, err := a.buildFullSnapshotLocked("Export " + time.Now().Format("2006-01-02 15:04"))
		a.mu.RUnlock()
		if err != nil {
			return "", err
		}
		payload = snap
	}

	savePath, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "Export Market Snapshot",
		DefaultFilename: defaultName,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Market Snapshot (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(savePath) == "" {
		return "", nil // user cancelled
	}

	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(savePath, b, 0644); err != nil {
		return "", err
	}
	return savePath, nil
}

// ImportMarketSnapshot opens a native Open dialog to load a friend's exported
// snapshot JSON into local market_snapshots/ so it can be restored or compared.
func (a *App) ImportMarketSnapshot() (MarketSnapshotMeta, error) {
	if a.ctx == nil {
		return MarketSnapshotMeta{}, fmt.Errorf("window context not ready")
	}

	openPath, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Import Market Snapshot",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Market Snapshot (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return MarketSnapshotMeta{}, err
	}
	if strings.TrimSpace(openPath) == "" {
		return MarketSnapshotMeta{}, nil // user cancelled
	}

	b, err := os.ReadFile(openPath)
	if err != nil {
		return MarketSnapshotMeta{}, err
	}

	var snap marketSnapshotFile
	if err := json.Unmarshal(b, &snap); err != nil || len(snap.Records) == 0 {
		// Also support raw []MarketOfferRecord exports
		var rawRecords []MarketOfferRecord
		if err2 := json.Unmarshal(b, &rawRecords); err2 != nil || len(rawRecords) == 0 {
			return MarketSnapshotMeta{}, fmt.Errorf("file does not contain valid market snapshot records")
		}
		snap.Records = rawRecords
	}

	rooms := make(map[int]bool)
	for _, r := range snap.Records {
		if r.RoomID > 0 {
			rooms[r.RoomID] = true
		}
	}
	now := time.Now()
	baseName := strings.TrimSuffix(filepath.Base(openPath), filepath.Ext(openPath))
	label := strings.TrimSpace(snap.Meta.Label)
	if label == "" {
		label = "Imported: " + baseName
	}
	meta := MarketSnapshotMeta{
		ID:        "imp_" + now.Format("2006-01-02_15-04-05"),
		Label:     label,
		CreatedAt: now.Format("2006-01-02 15:04:05"),
		ItemCount: len(snap.Records),
		RoomCount: len(rooms),
	}
	snap.Meta = meta

	dir := a.snapshotsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return MarketSnapshotMeta{}, err
	}
	outBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return MarketSnapshotMeta{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, meta.ID+".json"), outBytes, 0600); err != nil {
		return MarketSnapshotMeta{}, err
	}
	return meta, nil
}

// CompareMarketSnapshot compares a saved snapshot against the current live market records,
// highlighting price drops, price increases, newly seen items, and removed items.
func (a *App) CompareMarketSnapshot(id string) ([]MarketCompareRow, error) {
	snap, err := a.readMarketSnapshotFile(id)
	if err != nil {
		return nil, err
	}
	a.mu.RLock()
	live := make([]MarketOfferRecord, len(a.marketRecords))
	copy(live, a.marketRecords)
	a.mu.RUnlock()

	return compareMarketLists(snap.Records, live), nil
}

func compareMarketLists(oldList, newList []MarketOfferRecord) []MarketCompareRow {
	type itemKey struct {
		cls   string
		color string
	}
	bestByKey := func(list []MarketOfferRecord) map[itemKey]MarketOfferRecord {
		m := make(map[itemKey]MarketOfferRecord)
		for _, r := range list {
			if r.IsCoinOffer || r.PriceNum <= 0 || !r.ExchangeIsCoin {
				continue
			}
			k := itemKey{cls: strings.ToLower(r.ClassName), color: normalizeColorKey(r.ColorRaw)}
			if prev, ok := m[k]; !ok || r.PriceNum < prev.PriceNum {
				m[k] = r
			}
		}
		return m
	}

	oldMap := bestByKey(oldList)
	newMap := bestByKey(newList)
	var rows []MarketCompareRow

	for k, n := range newMap {
		if o, existed := oldMap[k]; existed {
			diff := n.PriceNum - o.PriceNum
			if diff == 0 {
				continue
			}
			status := "increased"
			if diff < 0 {
				status = "dropped"
			}
			rows = append(rows, MarketCompareRow{
				Status:    status,
				ItemName:  n.Name,
				ClassName: n.ClassName,
				ColorHex:  n.ColorHex,
				OldPrice:  o.PriceText,
				NewPrice:  n.PriceText,
				Diff:      diff,
				RoomID:    n.RoomID,
				RoomName:  n.RoomName,
			})
		} else {
			rows = append(rows, MarketCompareRow{
				Status:    "new",
				ItemName:  n.Name,
				ClassName: n.ClassName,
				ColorHex:  n.ColorHex,
				OldPrice:  "—",
				NewPrice:  n.PriceText,
				Diff:      0,
				RoomID:    n.RoomID,
				RoomName:  n.RoomName,
			})
		}
	}
	for k, o := range oldMap {
		if _, exists := newMap[k]; !exists {
			rows = append(rows, MarketCompareRow{
				Status:    "removed",
				ItemName:  o.Name,
				ClassName: o.ClassName,
				ColorHex:  o.ColorHex,
				OldPrice:  o.PriceText,
				NewPrice:  "—",
				Diff:      0,
				RoomID:    o.RoomID,
				RoomName:  o.RoomName,
			})
		}
	}

	order := map[string]int{"dropped": 0, "increased": 1, "new": 2, "removed": 3}
	sort.Slice(rows, func(i, j int) bool {
		if order[rows[i].Status] != order[rows[j].Status] {
			return order[rows[i].Status] < order[rows[j].Status]
		}
		if rows[i].Diff != rows[j].Diff {
			return rows[i].Diff < rows[j].Diff
		}
		return rows[i].ItemName < rows[j].ItemName
	})
	return rows
}
