package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	bobbaBaseURL         = "https://bobba.me/api/get_rare"
	bobbaAutocompleteURL = "https://bobba.me/api/get_rare_autocomplete"
	bobbaCacheTTL        = 7 * 24 * time.Hour
	bobbaMissCacheTTL    = 7 * 24 * time.Hour
	bobbaRateDelay       = 550 * time.Millisecond // polite pacing for public autocomplete + get_rare
)

type bobbaConfig struct {
	APIKey string `json:"apiKey"`
}

// BobbaCacheEntry caches one item's lookup result from bobba.me.
type BobbaCacheEntry struct {
	Name        string `json:"name"`
	Found       bool   `json:"found"`
	Value       int    `json:"value"`
	Collection  string `json:"collection,omitempty"`
	LastUpdated string `json:"lastUpdated,omitempty"`
	FetchedAt   int64  `json:"fetchedAt"`
}

type bobbaAPIResponse struct {
	OK          bool `json:"ok"`
	RareDetails struct {
		Name           string `json:"name"`
		CollectionName string `json:"collectionName"`
	} `json:"rareDetails"`
	ValueDetails struct {
		HabloonValue string `json:"habloonValue"`
		LastUpdated  string `json:"lastUpdated"`
	} `json:"valueDetails"`
}

type bobbaAutocompleteItem struct {
	Name string `json:"name"`
}

func bobbaDataDir() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if !strings.Contains(strings.ToLower(dir), "go-build") && !strings.Contains(strings.ToLower(dir), "temp") {
			return dir
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

func (a *App) initBobba() {
	dir := bobbaDataDir()
	cfgPath := filepath.Join(dir, "bobba_config.local.json")
	cachePath := filepath.Join(dir, "bobba_cache.local.json")
	marketPath := filepath.Join(dir, "market_records.local.json")

	a.mu.Lock()
	a.bobbaConfigPath = cfgPath
	a.bobbaCachePath = cachePath
	a.marketRecordsPath = marketPath
	a.bobbaAutoLookup = true
	if a.bobbaCache == nil {
		a.bobbaCache = make(map[string]BobbaCacheEntry)
	}
	if a.bobbaPending == nil {
		a.bobbaPending = make(map[string]bool)
	}
	if a.bobbaQueue == nil {
		a.bobbaQueue = make(chan string, 512)
	}
	a.mu.Unlock()

	if b, err := os.ReadFile(cfgPath); err == nil {
		var cfg bobbaConfig
		if json.Unmarshal(b, &cfg) == nil && strings.TrimSpace(cfg.APIKey) != "" {
			a.mu.Lock()
			a.bobbaAPIKey = strings.TrimSpace(cfg.APIKey)
			a.mu.Unlock()
		}
	}
	if b, err := os.ReadFile(cachePath); err == nil {
		var loaded map[string]BobbaCacheEntry
		if json.Unmarshal(b, &loaded) == nil && loaded != nil {
			a.mu.Lock()
			a.bobbaCache = loaded
			a.mu.Unlock()
		}
	}
	if b, err := os.ReadFile(marketPath); err == nil {
		var loaded []MarketOfferRecord
		if json.Unmarshal(b, &loaded) == nil && len(loaded) > 0 {
			a.mu.Lock()
			a.marketRecords = loaded
			a.mu.Unlock()
		}
	}

	go a.runBobbaWorker()
}

func (a *App) saveMarketRecordsAsync() {
	a.mu.RLock()
	path := a.marketRecordsPath
	if path == "" {
		a.mu.RUnlock()
		return
	}
	snapshot := make([]MarketOfferRecord, len(a.marketRecords))
	copy(snapshot, a.marketRecords)
	a.mu.RUnlock()

	go func() {
		if b, err := json.Marshal(snapshot); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	}()
}

func (a *App) SetBobbaAutoLookup(enabled bool) {
	a.mu.Lock()
	a.bobbaAutoLookup = enabled
	a.mu.Unlock()
}

func (a *App) LookupBobbaItem(itemName string) error {
	clean := strings.TrimSpace(itemName)
	if clean == "" {
		return fmt.Errorf("item name required")
	}
	a.mu.Lock()
	a.bobbaRateLimited = false // allow manual retry
	delete(a.bobbaCache, strings.ToLower(clean))
	a.mu.Unlock()
	a.enqueueBobbaLookup(clean, true)
	return nil
}

func (a *App) SetBobbaAPIKey(key string) error {
	clean := strings.TrimSpace(key)
	a.mu.Lock()
	a.bobbaAPIKey = clean
	a.bobbaRateLimited = false
	cfgPath := a.bobbaConfigPath
	a.mu.Unlock()

	if cfgPath != "" {
		b, err := json.MarshalIndent(bobbaConfig{APIKey: clean}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(cfgPath, b, 0600); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) GetBobbaStatus() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	cachedFound := 0
	for _, e := range a.bobbaCache {
		if e.Found {
			cachedFound++
		}
	}
	return map[string]interface{}{
		"configured":  a.bobbaAPIKey != "",
		"autoLookup":  a.bobbaAutoLookup,
		"rateLimited": a.bobbaRateLimited,
		"cached":      cachedFound,
		"pending":     len(a.bobbaPending),
	}
}

func (a *App) enqueueBobbaLookup(itemName string, force bool) {
	clean := strings.TrimSpace(itemName)
	if clean == "" {
		return
	}
	key := strings.ToLower(clean)

	a.mu.Lock()
	if a.bobbaAPIKey == "" || a.bobbaQueue == nil || a.bobbaRateLimited {
		a.mu.Unlock()
		return
	}
	if !force && !a.bobbaAutoLookup {
		a.mu.Unlock()
		return
	}
	if !force {
		if entry, ok := a.bobbaCache[key]; ok {
			ttl := bobbaCacheTTL
			if !entry.Found {
				ttl = bobbaMissCacheTTL
			}
			if time.Since(time.Unix(entry.FetchedAt, 0)) < ttl {
				a.mu.Unlock()
				return
			}
		}
	}
	if a.bobbaPending[key] {
		a.mu.Unlock()
		return
	}
	a.bobbaPending[key] = true
	a.mu.Unlock()

	select {
	case a.bobbaQueue <- clean:
	default:
		a.mu.Lock()
		delete(a.bobbaPending, key)
		a.mu.Unlock()
	}
}

func (a *App) lookupBobbaValueLocked(itemName string) (BobbaCacheEntry, bool) {
	if a.bobbaCache == nil {
		return BobbaCacheEntry{}, false
	}
	entry, ok := a.bobbaCache[strings.ToLower(strings.TrimSpace(itemName))]
	if !ok || !entry.Found || entry.Value <= 0 {
		return BobbaCacheEntry{}, false
	}
	return entry, true
}

func (a *App) runBobbaWorker() {
	client := &http.Client{Timeout: 8 * time.Second}
	dirty := 0
	for name := range a.bobbaQueue {
		key := strings.ToLower(strings.TrimSpace(name))
		a.mu.RLock()
		apiKey := a.bobbaAPIKey
		limited := a.bobbaRateLimited
		a.mu.RUnlock()

		if apiKey == "" || limited {
			a.mu.Lock()
			delete(a.bobbaPending, key)
			a.mu.Unlock()
			continue
		}

		// Step 1: Free public autocomplete pre-check (0 API quota spent on non-rares!)
		canonical, isRare, autoOK := checkBobbaAutocomplete(client, name)
		if autoOK && !isRare {
			a.mu.Lock()
			delete(a.bobbaPending, key)
			a.bobbaCache[key] = BobbaCacheEntry{
				Name:      name,
				Found:     false,
				FetchedAt: time.Now().Unix(),
			}
			dirty++
			a.mu.Unlock()
			a.maybeFlushBobbaCache(&dirty)
			time.Sleep(bobbaRateDelay)
			continue
		}
		queryName := name
		if canonical != "" {
			queryName = canonical
		}

		// Step 2: Fetch value from /get_rare (uses 1 of 50/day quota, cached for 7 days)
		entry, status := fetchBobbaRare(client, apiKey, queryName)
		a.mu.Lock()
		delete(a.bobbaPending, key)
		switch status {
		case http.StatusOK, http.StatusNotFound:
			a.bobbaCache[key] = entry
			dirty++
		case http.StatusTooManyRequests:
			a.bobbaRateLimited = true
		}
		a.mu.Unlock()

		a.maybeFlushBobbaCache(&dirty)
		time.Sleep(bobbaRateDelay)
	}
}

func (a *App) maybeFlushBobbaCache(dirty *int) {
	a.mu.Lock()
	cachePath := a.bobbaCachePath
	shouldSave := *dirty >= 3 || len(a.bobbaPending) == 0
	var snapshot map[string]BobbaCacheEntry
	if shouldSave && *dirty > 0 && cachePath != "" {
		snapshot = make(map[string]BobbaCacheEntry, len(a.bobbaCache))
		for k, v := range a.bobbaCache {
			snapshot[k] = v
		}
		*dirty = 0
	}
	a.mu.Unlock()

	if snapshot != nil {
		if b, err := json.Marshal(snapshot); err == nil {
			_ = os.WriteFile(cachePath, b, 0600)
		}
	}
}

// checkBobbaAutocomplete uses Bobba's free public endpoint (?query=...) to verify
// whether an item is actually a tracked rare BEFORE spending a /get_rare API request.
func checkBobbaAutocomplete(client *http.Client, itemName string) (canonical string, found bool, ok bool) {
	u := fmt.Sprintf("%s?query=%s", bobbaAutocompleteURL, url.QueryEscape(itemName))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", false, false
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", false, false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", false, false
	}
	var items []bobbaAutocompleteItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return "", false, false
	}
	target := strings.ToLower(strings.TrimSpace(itemName))
	for _, it := range items {
		if strings.ToLower(strings.TrimSpace(it.Name)) == target {
			return strings.TrimSpace(it.Name), true, true
		}
	}
	return "", false, true
}

func parseBobbaNumericValue(raw string) int {
	clean := strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if clean == "" {
		return 0
	}
	if v, err := strconv.Atoi(clean); err == nil && v > 0 {
		return v
	}
	if f, err := strconv.ParseFloat(clean, 64); err == nil && f > 0 {
		return int(math.Round(f))
	}
	return 0
}

func fetchBobbaRare(client *http.Client, apiKey string, itemName string) (BobbaCacheEntry, int) {
	u := fmt.Sprintf("%s?rare=%s", bobbaBaseURL, url.QueryEscape(itemName))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return BobbaCacheEntry{}, 0
	}
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return BobbaCacheEntry{}, 0
	}
	defer resp.Body.Close()

	nowUnix := time.Now().Unix()
	if resp.StatusCode == http.StatusNotFound {
		return BobbaCacheEntry{Name: itemName, Found: false, FetchedAt: nowUnix}, http.StatusNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return BobbaCacheEntry{}, http.StatusTooManyRequests
	}
	if resp.StatusCode != http.StatusOK {
		return BobbaCacheEntry{}, resp.StatusCode
	}

	var parsed bobbaAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return BobbaCacheEntry{}, 0
	}
	val := parseBobbaNumericValue(parsed.ValueDetails.HabloonValue)
	if !parsed.OK || val <= 0 {
		return BobbaCacheEntry{Name: itemName, Found: false, FetchedAt: nowUnix}, http.StatusNotFound
	}
	resolvedName := strings.TrimSpace(parsed.RareDetails.Name)
	if resolvedName == "" {
		resolvedName = itemName
	}
	return BobbaCacheEntry{
		Name:        resolvedName,
		Found:       true,
		Value:       val,
		Collection:  strings.TrimSpace(parsed.RareDetails.CollectionName),
		LastUpdated: strings.TrimSpace(parsed.ValueDetails.LastUpdated),
		FetchedAt:   nowUnix,
	}, http.StatusOK
}
