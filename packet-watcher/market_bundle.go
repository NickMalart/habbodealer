package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const marketBundleFormat = "origins-market-bundle"

// MarketShareBundle packages Market Watcher offers, Bobba Values, Profit Flips
// archive state, and Room Tour rooms into one portable JSON file for sharing.
type MarketShareBundle struct {
	Format        string                     `json:"format"`
	Version       int                        `json:"version"`
	ExportedAt    string                     `json:"exportedAt"`
	MarketRecords []MarketOfferRecord        `json:"marketRecords"`
	BobbaCache    map[string]BobbaCacheEntry `json:"bobbaCache"`
	ArchivedFlips []string                   `json:"archivedFlips"`
	TourRooms     []TourRoom                 `json:"tourRooms"`
	FurniCatalog  []FurniCatalogItem         `json:"furniCatalog,omitempty"`
}

// MarketBundleSummary reports counts for an exported or imported bundle.
type MarketBundleSummary struct {
	Path          string `json:"path,omitempty"`
	MarketCount   int    `json:"marketCount"`
	BobbaCount    int    `json:"bobbaCount"`
	TourRoomCount int    `json:"tourRoomCount"`
	FurniCount    int    `json:"furniCount"`
	ArchivedCount int    `json:"archivedCount"`
	ExportedAt    string `json:"exportedAt,omitempty"`
}

func (a *App) buildMarketShareBundle() MarketShareBundle {
	a.mu.RLock()
	market := make([]MarketOfferRecord, len(a.marketRecords))
	copy(market, a.marketRecords)

	bobba := make(map[string]BobbaCacheEntry, len(a.bobbaCache))
	for k, v := range a.bobbaCache {
		if v.Found && v.Value > 0 {
			bobba[k] = v
		}
	}

	archived := make([]string, 0, len(a.archivedFlips))
	for k, v := range a.archivedFlips {
		if v && strings.TrimSpace(k) != "" {
			archived = append(archived, k)
		}
	}
	sort.Strings(archived)

	rooms := make([]TourRoom, 0, len(a.tourRooms))
	for _, r := range a.tourRooms {
		if r.RoomID > 0 {
			rooms = append(rooms, r)
		}
	}
	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].RoomID < rooms[j].RoomID
	})

	furni := make([]FurniCatalogItem, 0, len(a.furniCatalog))
	for _, it := range a.furniCatalog {
		if strings.TrimSpace(it.ClassName) != "" && strings.TrimSpace(it.ObjectID) != "" {
			it.IconURL = "" // keep bundle compact; icons load locally on demand
			it.InCurrentRoom = false
			furni = append(furni, it)
		}
	}
	sort.Slice(furni, func(i, j int) bool {
		return strings.ToLower(furni[i].ClassName) < strings.ToLower(furni[j].ClassName)
	})
	a.mu.RUnlock()

	return MarketShareBundle{
		Format:        marketBundleFormat,
		Version:       1,
		ExportedAt:    time.Now().Format(time.RFC3339),
		MarketRecords: market,
		BobbaCache:    bobba,
		ArchivedFlips: archived,
		TourRooms:     rooms,
		FurniCatalog:  furni,
	}
}

func parseMarketShareBundle(data []byte) (MarketShareBundle, error) {
	var bundle MarketShareBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		return MarketShareBundle{}, fmt.Errorf("invalid market bundle JSON: %w", err)
	}
	if bundle.Format != marketBundleFormat {
		return MarketShareBundle{}, fmt.Errorf("not a Market Bundle file (expected format %q)", marketBundleFormat)
	}
	return bundle, nil
}

func (a *App) applyMarketShareBundle(bundle MarketShareBundle) (MarketBundleSummary, error) {
	market := make([]MarketOfferRecord, len(bundle.MarketRecords))
	copy(market, bundle.MarketRecords)
	for i := range market {
		if !market[i].IsCoinOffer && strings.TrimSpace(market[i].ClassName) != "" {
			market[i].Name = formatFurniClassName(market[i].ClassName)
		}
	}

	bobba := make(map[string]BobbaCacheEntry, len(bundle.BobbaCache))
	for k, v := range bundle.BobbaCache {
		cleanKey := strings.ToLower(strings.TrimSpace(k))
		if cleanKey == "" && strings.TrimSpace(v.Name) != "" {
			cleanKey = strings.ToLower(strings.TrimSpace(v.Name))
		}
		if cleanKey == "" || !v.Found || v.Value <= 0 {
			continue
		}
		bobba[cleanKey] = v
	}

	archived := make(map[string]bool, len(bundle.ArchivedFlips))
	archivedList := make([]string, 0, len(bundle.ArchivedFlips))
	for _, k := range bundle.ArchivedFlips {
		clean := strings.TrimSpace(k)
		if clean != "" && !archived[clean] {
			archived[clean] = true
			archivedList = append(archivedList, clean)
		}
	}
	sort.Strings(archivedList)

	rooms := make(map[int]TourRoom, len(bundle.TourRooms))
	roomList := make([]TourRoom, 0, len(bundle.TourRooms))
	for _, r := range bundle.TourRooms {
		if r.RoomID > 0 {
			rooms[r.RoomID] = r
		}
	}
	for _, r := range rooms {
		roomList = append(roomList, r)
	}
	sort.Slice(roomList, func(i, j int) bool {
		return roomList[i].RoomID < roomList[j].RoomID
	})

	furniMap := make(map[string]FurniCatalogItem, len(bundle.FurniCatalog))
	furniList := make([]FurniCatalogItem, 0, len(bundle.FurniCatalog))
	for _, it := range bundle.FurniCatalog {
		clsLow := strings.ToLower(strings.TrimSpace(it.ClassName))
		if clsLow == "" || strings.TrimSpace(it.ObjectID) == "" {
			continue
		}
		it.Name = formatFurniClassName(it.ClassName)
		it.IconURL = ""
		furniMap[clsLow] = it
	}
	for _, it := range furniMap {
		furniList = append(furniList, it)
	}
	sort.Slice(furniList, func(i, j int) bool {
		return strings.ToLower(furniList[i].ClassName) < strings.ToLower(furniList[j].ClassName)
	})

	a.mu.Lock()
	a.marketRecords = market
	a.bobbaCache = bobba
	a.archivedFlips = archived
	a.tourRooms = rooms
	a.furniCatalog = furniMap
	marketPath := a.marketRecordsPath
	bobbaPath := a.bobbaCachePath
	archivedPath := a.archivedFlipsPath
	tourPath := a.roomTourPath
	furniPath := a.furniCatalogPath
	a.mu.Unlock()

	if marketPath != "" {
		if b, err := json.Marshal(market); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("encode market records: %w", err)
		} else if err := os.WriteFile(marketPath, b, 0600); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("write market records: %w", err)
		}
	}
	if bobbaPath != "" {
		if b, err := json.Marshal(bobba); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("encode Bobba cache: %w", err)
		} else if err := os.WriteFile(bobbaPath, b, 0600); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("write Bobba cache: %w", err)
		}
	}
	if archivedPath != "" {
		if b, err := json.Marshal(archivedList); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("encode archived flips: %w", err)
		} else if err := os.WriteFile(archivedPath, b, 0600); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("write archived flips: %w", err)
		}
	}
	if tourPath != "" {
		if b, err := json.Marshal(roomList); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("encode room tour list: %w", err)
		} else if err := os.WriteFile(tourPath, b, 0600); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("write room tour list: %w", err)
		}
	}
	if furniPath != "" {
		if b, err := json.Marshal(furniList); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("encode furni catalog: %w", err)
		} else if err := os.WriteFile(furniPath, b, 0600); err != nil {
			return MarketBundleSummary{}, fmt.Errorf("write furni catalog: %w", err)
		}
	}

	return MarketBundleSummary{
		MarketCount:   len(market),
		BobbaCount:    len(bobba),
		TourRoomCount: len(roomList),
		FurniCount:    len(furniList),
		ArchivedCount: len(archivedList),
		ExportedAt:    bundle.ExportedAt,
	}, nil
}

// ExportMarketBundle saves Market Watcher, Bobba Values, Profit Flips archives,
// and Room Tour rooms into one shareable JSON file.
func (a *App) ExportMarketBundle() (MarketBundleSummary, error) {
	if a.ctx == nil {
		return MarketBundleSummary{}, fmt.Errorf("window context not ready")
	}
	bundle := a.buildMarketShareBundle()
	defaultName := fmt.Sprintf("origins-market-bundle-%s.json", time.Now().Format("2006-01-02"))
	savePath, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title:           "Export Market Bundle (Market + Bobba + Flips + Room Tour)",
		DefaultFilename: defaultName,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Origins Market Bundle (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return MarketBundleSummary{}, err
	}
	if strings.TrimSpace(savePath) == "" {
		return MarketBundleSummary{}, nil // user cancelled
	}
	data, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return MarketBundleSummary{}, fmt.Errorf("encode market bundle: %w", err)
	}
	if err := os.WriteFile(savePath, data, 0600); err != nil {
		return MarketBundleSummary{}, fmt.Errorf("write market bundle: %w", err)
	}
	return MarketBundleSummary{
		Path:          savePath,
		MarketCount:   len(bundle.MarketRecords),
		BobbaCount:    len(bundle.BobbaCache),
		TourRoomCount: len(bundle.TourRooms),
		FurniCount:    len(bundle.FurniCatalog),
		ArchivedCount: len(bundle.ArchivedFlips),
		ExportedAt:    bundle.ExportedAt,
	}, nil
}

// ImportMarketBundle loads a shared Market Bundle JSON file and replaces local
// Market Watcher, Bobba Values, Profit Flips archives, and Room Tour data.
func (a *App) ImportMarketBundle() (MarketBundleSummary, error) {
	if a.ctx == nil {
		return MarketBundleSummary{}, fmt.Errorf("window context not ready")
	}
	openPath, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Import Market Bundle (Market + Bobba + Flips + Room Tour)",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Origins Market Bundle (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return MarketBundleSummary{}, err
	}
	if strings.TrimSpace(openPath) == "" {
		return MarketBundleSummary{}, nil // user cancelled
	}
	const maxBundleBytes = 64 << 20
	info, err := os.Stat(openPath)
	if err != nil {
		return MarketBundleSummary{}, fmt.Errorf("inspect market bundle: %w", err)
	}
	if info.Size() > maxBundleBytes {
		return MarketBundleSummary{}, fmt.Errorf("market bundle is too large (maximum 64 MiB)")
	}
	data, err := os.ReadFile(openPath)
	if err != nil {
		return MarketBundleSummary{}, fmt.Errorf("read market bundle: %w", err)
	}
	bundle, err := parseMarketShareBundle(data)
	if err != nil {
		return MarketBundleSummary{}, err
	}
	summary, err := a.applyMarketShareBundle(bundle)
	if err != nil {
		return MarketBundleSummary{}, err
	}
	summary.Path = openPath
	return summary, nil
}
