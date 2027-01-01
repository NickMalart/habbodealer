package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// BobbaCacheEntry caches one item's value imported from Bobba CSV or scan.
type BobbaCacheEntry struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	Found       bool   `json:"found"`
	Value       int    `json:"value"`
	Rel         string `json:"rel,omitempty"`
	Href        string `json:"href,omitempty"`
	Collection  string `json:"collection,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`
	LastUpdated string `json:"lastUpdated,omitempty"`
	FetchedAt   int64  `json:"fetchedAt"`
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
	cachePath := filepath.Join(dir, "bobba_cache.local.json")
	marketPath := filepath.Join(dir, "market_records.local.json")
	archivedFlipsPath := filepath.Join(dir, "archived_flips.local.json")
	furniCatalogPath := filepath.Join(dir, "furni_catalog.local.json")

	a.mu.Lock()
	a.bobbaCachePath = cachePath
	a.marketRecordsPath = marketPath
	a.archivedFlipsPath = archivedFlipsPath
	a.furniCatalogPath = furniCatalogPath
	if a.bobbaCache == nil {
		a.bobbaCache = make(map[string]BobbaCacheEntry)
	}
	if a.archivedFlips == nil {
		a.archivedFlips = make(map[string]bool)
	}
	if a.furniCatalog == nil {
		a.furniCatalog = make(map[string]FurniCatalogItem)
	}
	if a.stallResultsByClass == nil {
		a.stallResultsByClass = make(map[string]StallLookupResult)
	}
	a.mu.Unlock()

	if b, err := os.ReadFile(furniCatalogPath); err == nil {
		var loaded []FurniCatalogItem
		if json.Unmarshal(b, &loaded) == nil {
			a.mu.Lock()
			for _, it := range loaded {
				cls := strings.ToLower(strings.TrimSpace(it.ClassName))
				cleanID := sanitizeFurniObjectID(it.ObjectID)
				if cls != "" && cleanID != "" {
					it.ObjectID = cleanID
					it.Name = formatFurniClassName(it.ClassName)
					a.furniCatalog[cls] = it
				}
			}
			a.mu.Unlock()
		}
	}

	if b, err := os.ReadFile(archivedFlipsPath); err == nil {
		var loaded []string
		if json.Unmarshal(b, &loaded) == nil {
			a.mu.Lock()
			for _, k := range loaded {
				if strings.TrimSpace(k) != "" {
					a.archivedFlips[k] = true
				}
			}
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
			for i := range loaded {
				if !loaded[i].IsCoinOffer && strings.TrimSpace(loaded[i].ClassName) != "" {
					loaded[i].Name = formatFurniClassName(loaded[i].ClassName)
				}
			}
			a.mu.Lock()
			a.marketRecords = loaded
			a.mu.Unlock()
		}
	}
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

func (a *App) lookupBobbaEntryLocked(itemName string) (BobbaCacheEntry, bool) {
	if a.bobbaCache == nil {
		return BobbaCacheEntry{}, false
	}
	entry, ok := a.bobbaCache[strings.ToLower(strings.TrimSpace(itemName))]
	if !ok {
		return BobbaCacheEntry{}, false
	}
	return entry, true
}

func (a *App) lookupBobbaValueLocked(itemName string) (BobbaCacheEntry, bool) {
	entry, ok := a.lookupBobbaEntryLocked(itemName)
	if !ok || !entry.Found || entry.Value <= 0 {
		return BobbaCacheEntry{}, false
	}
	return entry, true
}

const (
	bobbaDefaultValuesURL    = "https://bobba.me/values?valued=1"
	bobbaBrowserStartTimeout = 20 * time.Second
	bobbaValuesReadTimeout   = 90 * time.Second
	bobbaValuesPollInterval  = 750 * time.Millisecond
	bobbaValuesExpression    = `(() => {
		const element = document.querySelector('#live-rares');
		if (element) {
			const data = JSON.parse(element.textContent);
			return { updated: data.updated || '', rares: (data.rares || []).map(rare => ({ id: rare.id ?? 0, name: rare.name || '', avg: rare.avg, rel: rare.rel || '', href: rare.href || '', category: rare.catName || rare.cat || '', subcategory: rare.subName || rare.sub || '' })) };
		}
		const pageText = (document.title + ' ' + (document.body ? document.body.innerText : '')).toLowerCase();
		if (pageText.includes('unauthorized access') || (pageText.includes('firewall') && pageText.includes('blocking your connection'))) {
			return { blocked: true };
		}
		return null;
	})()`
)

var errBobbaFirewallBlocked = errors.New("Bobba's firewall blocked this network. Stop automated retries; use Import CSV with an exported Bobba values CSV file.")

func bobbaValuesTargetURL() string {
	if override := strings.TrimSpace(os.Getenv("BOBBA_VALUES_URL")); override != "" {
		return override
	}
	return bobbaDefaultValuesURL
}

// BobbaValueItem is the exact subset of Bobba's embedded rare data used by the app.
type BobbaValueItem struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Avg         *float64 `json:"avg"`
	Rel         string   `json:"rel"`
	Href        string   `json:"href"`
	Category    string   `json:"category"`
	Subcategory string   `json:"subcategory"`
}

type bobbaValuesPayload struct {
	Updated string           `json:"updated"`
	Rares   []BobbaValueItem `json:"rares"`
}

// BobbaScanResult is returned to the Bobba Values tab after scan or CSV import.
type BobbaScanResult struct {
	Count        int              `json:"count"`
	Added        int              `json:"added"`
	UpdatedCount int              `json:"updatedCount"`
	Unchanged    int              `json:"unchanged"`
	Updated      string           `json:"updated"`
	Items        []BobbaValueItem `json:"items"`
	Browser      string           `json:"browser"`
}

func parseBobbaValuesPayload(data []byte) (bobbaValuesPayload, error) {
	var payload bobbaValuesPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return bobbaValuesPayload{}, fmt.Errorf("invalid Bobba values JSON: %w", err)
	}
	if payload.Rares == nil {
		return bobbaValuesPayload{}, fmt.Errorf("Bobba values JSON is missing the rares array")
	}
	return payload, nil
}

func parseBobbaValuesEvaluation(data []byte) (*bobbaValuesPayload, error) {
	var metadata struct {
		Blocked bool `json:"blocked"`
	}
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("invalid Bobba browser evaluation: %w", err)
	}
	if metadata.Blocked {
		return nil, errBobbaFirewallBlocked
	}
	payload, err := parseBobbaValuesPayload(data)
	if err != nil {
		return nil, err
	}
	return &payload, nil
}

// importBobbaValues imports exact current values into the cache already consumed by
// Market Watcher and Profit Flips. Null, zero, negative, and duplicate entries are skipped.
// Existing cached entries are only replaced when their numeric price has changed.
func (a *App) importBobbaValues(payload bobbaValuesPayload) (BobbaScanResult, error) {
	now := time.Now().Unix()
	valued := make([]BobbaValueItem, 0, len(payload.Rares))
	seen := make(map[string]bool)
	added := 0
	updatedCount := 0
	unchanged := 0

	a.mu.Lock()
	if a.bobbaCache == nil {
		a.bobbaCache = make(map[string]BobbaCacheEntry)
	}
	for _, item := range payload.Rares {
		name := strings.TrimSpace(item.Name)
		if name == "" || item.Avg == nil || math.IsNaN(*item.Avg) || math.IsInf(*item.Avg, 0) || *item.Avg <= 0 {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		value := int(math.Round(*item.Avg))
		if value <= 0 {
			continue
		}
		seen[key] = true
		item.Name = name
		item.Category = strings.TrimSpace(item.Category)
		item.Subcategory = strings.TrimSpace(item.Subcategory)
		item.Rel = strings.TrimSpace(item.Rel)
		item.Href = strings.TrimSpace(item.Href)
		valued = append(valued, item)

		if existing, exists := a.bobbaCache[key]; exists && existing.Found {
			if existing.Value == value {
				unchanged++
				continue
			}
			updatedCount++
		} else {
			added++
		}
		a.bobbaCache[key] = BobbaCacheEntry{
			ID:          item.ID,
			Name:        name,
			Found:       true,
			Value:       value,
			Rel:         item.Rel,
			Href:        item.Href,
			Collection:  item.Category,
			Subcategory: item.Subcategory,
			LastUpdated: strings.TrimSpace(payload.Updated),
			FetchedAt:   now,
		}
	}
	cachePath := a.bobbaCachePath
	snapshot := make(map[string]BobbaCacheEntry, len(a.bobbaCache))
	for key, entry := range a.bobbaCache {
		snapshot[key] = entry
	}
	mergedItems, latestUpdated := bobbaItemsFromCache(a.bobbaCache)
	a.mu.Unlock()

	if len(valued) == 0 {
		return BobbaScanResult{}, fmt.Errorf("no valued rares with a positive numeric avg were found")
	}
	if cachePath != "" && (added > 0 || updatedCount > 0) {
		data, err := json.Marshal(snapshot)
		if err != nil {
			return BobbaScanResult{}, fmt.Errorf("encode Bobba cache: %w", err)
		}
		if err := os.WriteFile(cachePath, data, 0600); err != nil {
			return BobbaScanResult{}, fmt.Errorf("write Bobba cache: %w", err)
		}
	}
	updatedLabel := strings.TrimSpace(payload.Updated)
	if updatedLabel == "" {
		updatedLabel = latestUpdated
	}
	return BobbaScanResult{
		Count:        len(mergedItems),
		Added:        added,
		UpdatedCount: updatedCount,
		Unchanged:    unchanged,
		Updated:      updatedLabel,
		Items:        mergedItems,
	}, nil
}

func bobbaItemsFromCache(cache map[string]BobbaCacheEntry) ([]BobbaValueItem, string) {
	items := make([]BobbaValueItem, 0, len(cache))
	latestUpdated := ""
	for _, e := range cache {
		if !e.Found || e.Value <= 0 || strings.TrimSpace(e.Name) == "" {
			continue
		}
		avg := float64(e.Value)
		items = append(items, BobbaValueItem{
			ID:          e.ID,
			Name:        e.Name,
			Avg:         &avg,
			Rel:         e.Rel,
			Href:        e.Href,
			Category:    e.Collection,
			Subcategory: e.Subcategory,
		})
		if e.LastUpdated > latestUpdated {
			latestUpdated = e.LastUpdated
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items, latestUpdated
}

// GetBobbaValues returns all saved Bobba values currently persisted in the local cache.
func (a *App) GetBobbaValues() BobbaScanResult {
	a.mu.RLock()
	items, latestUpdated := bobbaItemsFromCache(a.bobbaCache)
	a.mu.RUnlock()
	return BobbaScanResult{
		Count:   len(items),
		Updated: latestUpdated,
		Items:   items,
		Browser: "saved cache",
	}
}

// ClearBobbaValues clears all saved Bobba values from memory and disk.
func (a *App) ClearBobbaValues() error {
	a.mu.Lock()
	a.bobbaCache = make(map[string]BobbaCacheEntry)
	cachePath := a.bobbaCachePath
	a.mu.Unlock()
	if cachePath != "" {
		if err := os.Remove(cachePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove Bobba cache: %w", err)
		}
	}
	return nil
}

func parseBobbaCSVFloat(raw string) (float64, bool) {
	clean := strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if clean == "" {
		return 0, false
	}
	if f, err := strconv.ParseFloat(clean, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0 {
		return f, true
	}
	// Fallback for strings like "10 Habloons"
	fields := strings.Fields(clean)
	if len(fields) > 0 {
		if f, err := strconv.ParseFloat(fields[0], 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0 {
			return f, true
		}
	}
	return 0, false
}

func parseBobbaValuesCSV(data []byte) (bobbaValuesPayload, error) {
	trimmed := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	reader := csv.NewReader(bytes.NewReader(trimmed))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return bobbaValuesPayload{}, fmt.Errorf("Bobba values CSV is empty")
		}
		return bobbaValuesPayload{}, fmt.Errorf("invalid Bobba values CSV header: %w", err)
	}

	col := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		if key != "" {
			col[key] = i
		}
	}
	nameIdx, hasName := col["name"]
	numIdx, hasNum := col["numericvalue"]
	priceIdx, hasPrice := col["price"]
	if !hasName || (!hasNum && !hasPrice) {
		return bobbaValuesPayload{}, fmt.Errorf("Bobba values CSV must include Name and NumericValue (or Price) columns")
	}

	getCell := func(row []string, key string) string {
		idx, ok := col[key]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	rares := make([]BobbaValueItem, 0, 256)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return bobbaValuesPayload{}, fmt.Errorf("parse Bobba values CSV: %w", err)
		}
		if nameIdx >= len(row) {
			continue
		}
		name := strings.TrimSpace(row[nameIdx])
		if name == "" {
			continue
		}
		var avgVal float64
		var ok bool
		if hasNum && numIdx < len(row) {
			avgVal, ok = parseBobbaCSVFloat(row[numIdx])
		}
		if !ok && hasPrice && priceIdx < len(row) {
			avgVal, ok = parseBobbaCSVFloat(row[priceIdx])
		}
		if !ok {
			continue
		}
		avgCopy := avgVal
		idVal, _ := strconv.Atoi(getCell(row, "id"))
		rares = append(rares, BobbaValueItem{
			ID:          idVal,
			Name:        name,
			Avg:         &avgCopy,
			Rel:         getCell(row, "releasevalue"),
			Href:        getCell(row, "url"),
			Category:    getCell(row, "category"),
			Subcategory: getCell(row, "subcategory"),
		})
	}
	return bobbaValuesPayload{
		Updated: time.Now().Format("2006-01-02"),
		Rares:   rares,
	}, nil
}

// ImportBobbaValuesCSV imports a user-selected Bobba values CSV file without
// opening a browser or calling any external API.
func (a *App) ImportBobbaValuesCSV() (BobbaScanResult, error) {
	if a.ctx == nil {
		return BobbaScanResult{}, fmt.Errorf("window context not ready")
	}
	openPath, err := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Import Bobba Values CSV",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Bobba Values CSV (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return BobbaScanResult{}, err
	}
	if strings.TrimSpace(openPath) == "" {
		return BobbaScanResult{}, nil // user cancelled
	}
	const maxBobbaValuesCSVBytes = 32 << 20
	info, err := os.Stat(openPath)
	if err != nil {
		return BobbaScanResult{}, fmt.Errorf("inspect Bobba values CSV: %w", err)
	}
	if info.Size() > maxBobbaValuesCSVBytes {
		return BobbaScanResult{}, fmt.Errorf("Bobba values CSV is too large (maximum 32 MiB)")
	}
	data, err := os.ReadFile(openPath)
	if err != nil {
		return BobbaScanResult{}, fmt.Errorf("read Bobba values CSV: %w", err)
	}
	payload, err := parseBobbaValuesCSV(data)
	if err != nil {
		return BobbaScanResult{}, err
	}
	result, err := a.importBobbaValues(payload)
	if err != nil {
		return BobbaScanResult{}, err
	}
	result.Browser = "CSV import"
	return result, nil
}

type bobbaBrowserProcess struct {
	cmd    *exec.Cmd
	waitCh chan error
}

func (p *bobbaBrowserProcess) Close() {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.cmd.Process.Pid)).Run()
	} else {
		_ = p.cmd.Process.Kill()
	}
	select {
	case <-p.waitCh:
	case <-time.After(5 * time.Second):
	}
}

func findBobbaBrowser() (string, error) {
	if override := strings.TrimSpace(os.Getenv("BOBBA_BROWSER")); override != "" {
		info, err := os.Stat(override)
		if err != nil || info.IsDir() {
			return "", fmt.Errorf("BOBBA_BROWSER does not point to a browser executable: %s", override)
		}
		return override, nil
	}

	candidates := make([]string, 0, 12)
	if runtime.GOOS == "windows" {
		for _, root := range []string{os.Getenv("PROGRAMFILES"), os.Getenv("PROGRAMFILES(X86)"), os.Getenv("LOCALAPPDATA")} {
			if root == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"),
			)
		}
	} else if runtime.GOOS == "darwin" {
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		)
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	for _, name := range []string{"chrome", "msedge", "google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("Chrome, Edge, or Chromium was not found; set BOBBA_BROWSER to the browser executable path")
}

func freeTCPPort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func startBobbaBrowser(browserPath, profileDir string, port int) (*bobbaBrowserProcess, error) {
	if err := os.MkdirAll(profileDir, 0700); err != nil {
		return nil, fmt.Errorf("create browser profile: %w", err)
	}
	cmd := exec.Command(browserPath,
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--user-data-dir="+profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-session-crashed-bubble",
		bobbaValuesTargetURL(),
	)
	cmd.Dir = filepath.Dir(browserPath)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start browser: %w", err)
	}
	process := &bobbaBrowserProcess{cmd: cmd, waitCh: make(chan error, 1)}
	go func() { process.waitCh <- cmd.Wait() }()
	return process, nil
}

type cdpTarget struct {
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cdpRequest struct {
	ID     int         `json:"id"`
	Method string      `json:"method"`
	Params interface{} `json:"params"`
}

type cdpResponse struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type cdpConn struct {
	conn   *websocket.Conn
	mu     sync.Mutex
	nextID int
}

func fetchCDPTargets(client *http.Client, endpoint string) ([]cdpTarget, error) {
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CDP endpoint returned HTTP %d", resp.StatusCode)
	}
	var targets []cdpTarget
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return nil, err
	}
	return targets, nil
}

func waitForCDPTargets(port int) ([]cdpTarget, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d/json/list", port)
	deadline := time.Now().Add(bobbaBrowserStartTimeout)
	var lastErr error
	for time.Now().Before(deadline) {
		targets, err := fetchCDPTargets(client, endpoint)
		if err == nil {
			for _, target := range targets {
				if target.Type == "page" && target.WebSocketDebuggerURL != "" {
					return targets, nil
				}
			}
			lastErr = fmt.Errorf("no debuggable page target is ready")
		} else {
			lastErr = err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, fmt.Errorf("browser debugging endpoint did not start: %v", lastErr)
}

func chooseCDPTarget(targets []cdpTarget) (cdpTarget, error) {
	for _, target := range targets {
		if target.Type == "page" && strings.Contains(strings.ToLower(target.URL), "bobba.me") && target.WebSocketDebuggerURL != "" {
			return target, nil
		}
	}
	for _, target := range targets {
		if target.Type == "page" && target.WebSocketDebuggerURL != "" {
			return target, nil
		}
	}
	return cdpTarget{}, fmt.Errorf("no debuggable browser page was found")
}

func dialCDP(rawURL string) (*cdpConn, error) {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, resp, err := dialer.Dial(rawURL, nil)
	if err != nil {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return nil, fmt.Errorf("connect to browser debugging socket: %w", err)
	}
	return &cdpConn{conn: conn, nextID: 1}, nil
}

func (c *cdpConn) Close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *cdpConn) call(method string, params interface{}, out interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	if err := c.conn.WriteJSON(cdpRequest{ID: id, Method: method, Params: params}); err != nil {
		return fmt.Errorf("send CDP %s: %w", method, err)
	}
	_ = c.conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	for {
		var message cdpResponse
		if err := c.conn.ReadJSON(&message); err != nil {
			return fmt.Errorf("read CDP %s: %w", method, err)
		}
		if message.ID != id {
			continue
		}
		if message.Error != nil {
			return fmt.Errorf("CDP %s: %s", method, message.Error.Message)
		}
		if out != nil && len(message.Result) > 0 {
			if err := json.Unmarshal(message.Result, out); err != nil {
				return fmt.Errorf("decode CDP %s result: %w", method, err)
			}
		}
		return nil
	}
}

type cdpEvaluateResponse struct {
	Result struct {
		Value json.RawMessage `json:"value"`
	} `json:"result"`
	ExceptionDetails json.RawMessage `json:"exceptionDetails"`
}

func evaluateBobbaValues(conn *cdpConn) (*bobbaValuesPayload, error) {
	var response cdpEvaluateResponse
	if err := conn.call("Runtime.evaluate", map[string]interface{}{
		"expression":    bobbaValuesExpression,
		"returnByValue": true,
	}, &response); err != nil {
		return nil, err
	}
	if len(response.ExceptionDetails) > 0 && string(response.ExceptionDetails) != "null" {
		return nil, fmt.Errorf("evaluate Bobba values: %s", string(response.ExceptionDetails))
	}
	if len(response.Result.Value) == 0 || string(response.Result.Value) == "null" {
		return nil, nil
	}
	return parseBobbaValuesEvaluation(response.Result.Value)
}

func waitForBobbaValues(conn *cdpConn) (*bobbaValuesPayload, error) {
	deadline := time.Now().Add(bobbaValuesReadTimeout)
	var lastErr error
	for time.Now().Before(deadline) {
		payload, err := evaluateBobbaValues(conn)
		if err == nil && payload != nil {
			return payload, nil
		}
		if errors.Is(err, errBobbaFirewallBlocked) {
			return nil, err
		}
		if err != nil {
			lastErr = err
		}
		time.Sleep(bobbaValuesPollInterval)
	}
	if lastErr != nil {
		return nil, fmt.Errorf("timed out waiting for #live-rares; complete any browser verification and retry: %v", lastErr)
	}
	return nil, fmt.Errorf("timed out waiting for #live-rares; complete any browser verification and retry")
}

// ScanBobbaValues opens a dedicated browser, reads Bobba's embedded values, imports
// them into the existing market cache, and closes only the browser it started.
func (a *App) ScanBobbaValues() (BobbaScanResult, error) {
	if !a.bobbaScanMu.TryLock() {
		return BobbaScanResult{}, fmt.Errorf("a Bobba values scan is already running")
	}
	defer a.bobbaScanMu.Unlock()

	browserPath, err := findBobbaBrowser()
	if err != nil {
		return BobbaScanResult{}, err
	}
	profileDir := strings.TrimSpace(os.Getenv("BOBBA_BROWSER_PROFILE"))
	if profileDir == "" {
		profileDir = filepath.Join(bobbaDataDir(), "bobba_browser_profile")
	}
	port, err := freeTCPPort()
	if err != nil {
		return BobbaScanResult{}, fmt.Errorf("allocate browser debugging port: %w", err)
	}
	process, err := startBobbaBrowser(browserPath, profileDir, port)
	if err != nil {
		return BobbaScanResult{}, err
	}
	defer process.Close()

	targets, err := waitForCDPTargets(port)
	if err != nil {
		return BobbaScanResult{}, err
	}
	target, err := chooseCDPTarget(targets)
	if err != nil {
		return BobbaScanResult{}, err
	}
	conn, err := dialCDP(target.WebSocketDebuggerURL)
	if err != nil {
		return BobbaScanResult{}, err
	}
	defer conn.Close()
	if err := conn.call("Page.navigate", map[string]string{"url": bobbaValuesTargetURL()}, nil); err != nil {
		return BobbaScanResult{}, err
	}
	payload, err := waitForBobbaValues(conn)
	if err != nil {
		return BobbaScanResult{}, err
	}
	result, err := a.importBobbaValues(*payload)
	if err != nil {
		return BobbaScanResult{}, err
	}
	result.Browser = filepath.Base(browserPath)
	return result, nil
}
