package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	g "xabbo.b7c.io/goearth"
)

// TourRoom represents one room discovered via Navigator search or added manually for Market Auto-Tour.
type TourRoom struct {
	RoomID      int    `json:"roomId"`
	Name        string `json:"name"`
	Owner       string `json:"owner"`
	Door        string `json:"door"` // "open", "closed", "password", ""
	UserCount   int    `json:"userCount"`
	MaxUsers    int    `json:"maxUsers"`
	Description string `json:"description"`
	Selected    bool   `json:"selected"`
	Status        string `json:"status"`
	StandsFound   int    `json:"standsFound"`
	LastScanned   string `json:"lastScanned"`
	LastScannedAt int64  `json:"lastScannedAt"`
}

// TourState is returned to the frontend for the Room Tour tab.
type TourState struct {
	Rooms       []TourRoom `json:"rooms"`
	TotalCount  int        `json:"totalCount"`
	SelectedCnt int        `json:"selectedCount"`
	DueCount    int        `json:"dueCount"`
	SkipMinutes int        `json:"skipMinutes"`
	Running          bool       `json:"running"`
	StatusText       string     `json:"statusText"`
	DiscoveryRunning bool       `json:"discoveryRunning"`
	DiscoveryDone    int        `json:"discoveryDone"`
	DiscoveryTotal   int        `json:"discoveryTotal"`
	DiscoveryFound   int        `json:"discoveryFound"`
	DiscoveryLabel   string     `json:"discoveryLabel"`
	IDScanStart      int        `json:"idScanStart"`
	IDScanCursor     int        `json:"idScanCursor"`
}

// isStarterHotelRoom returns true for the default starter room ("Hotel Room")
// every new Habbo Origins account receives, which floods room discovery scans.
func isStarterHotelRoom(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "hotel room")
}

func (a *App) initRoomTour() {
	dir := bobbaDataDir()
	path := filepath.Join(dir, "room_tour.local.json")
	cursorPath := filepath.Join(dir, "room_tour_cursor.local.json")
	a.mu.Lock()
	a.roomTourPath = path
	a.idScanCursorPath = cursorPath
	if a.tourSkipMinutes == 0 {
		a.tourSkipMinutes = 30
	}
	if a.tourRooms == nil {
		a.tourRooms = make(map[int]TourRoom)
	}
	a.mu.Unlock()

	if b, err := os.ReadFile(cursorPath); err == nil {
		var cur struct {
			StartID int `json:"startId"`
			LastID  int `json:"lastId"`
		}
		if json.Unmarshal(b, &cur) == nil && cur.LastID > 0 {
			a.mu.Lock()
			if cur.StartID > 0 {
				a.idScanStart = cur.StartID
			} else {
				a.idScanStart = 1
			}
			a.idScanCursor = cur.LastID
			a.mu.Unlock()
		}
	}

	if b, err := os.ReadFile(path); err == nil {
		var loaded []TourRoom
		if json.Unmarshal(b, &loaded) == nil {
			now := time.Now()
			a.mu.Lock()
			for _, r := range loaded {
				if r.RoomID <= 0 {
					continue
				}
				if isStarterHotelRoom(r.Name) && r.StandsFound == 0 {
					continue
				}
				if r.Door == "closed" || r.Door == "password" {
					r.Selected = false
				}
				// Backfill LastScannedAt for rooms scanned before Unix timestamps were added
				if r.LastScannedAt == 0 && r.LastScanned != "" {
					if t, err := time.ParseInLocation("15:04:05", r.LastScanned, now.Location()); err == nil {
						ts := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, now.Location())
						if ts.After(now.Add(5 * time.Minute)) {
							ts = ts.Add(-24 * time.Hour)
						}
						r.LastScannedAt = ts.Unix()
					}
				}
				a.tourRooms[r.RoomID] = r
			}
			a.mu.Unlock()
		}
	}
}

func (a *App) registerTourHeaders() {
	if a.ext == nil {
		return
	}
	h := a.ext.Headers()
	h.Add("PW_SBUSYF", g.Header{Dir: g.Out, Value: 13})
	h.Add("PW_SUSERF", g.Header{Dir: g.Out, Value: 16})
	h.Add("PW_SRCHF", g.Header{Dir: g.Out, Value: 17})
	h.Add("PW_GETFVRF", g.Header{Dir: g.Out, Value: 18})
	h.Add("PW_GETFLATINFO", g.Header{Dir: g.Out, Value: 21})
	h.Add("PW_GET_RECOMMENDED", g.Header{Dir: g.Out, Value: 264})
}

func (a *App) isProbedFlatLocked(flatID int) bool {
	if a.probedFlatIDs == nil {
		return false
	}
	t, ok := a.probedFlatIDs[flatID]
	if !ok {
		return false
	}
	if time.Since(t) > 12*time.Second {
		delete(a.probedFlatIDs, flatID)
		return false
	}
	return true
}

func (a *App) upsertDiscoveredTourRooms(rooms []TourRoom) {
	if len(rooms) == 0 {
		return
	}
	a.mu.Lock()
	if a.tourRooms == nil {
		a.tourRooms = make(map[int]TourRoom)
	}
	added := 0
	for _, r := range rooms {
		if r.RoomID <= 0 {
			continue
		}
		if isStarterHotelRoom(r.Name) && r.StandsFound == 0 {
			continue
		}
		if existing, ok := a.tourRooms[r.RoomID]; ok {
			// Preserve user's selection and scan history
			r.Selected = existing.Selected
			r.Status = existing.Status
			r.StandsFound = existing.StandsFound
			r.LastScanned = existing.LastScanned
			r.LastScannedAt = existing.LastScannedAt
			if r.Name == "" {
				r.Name = existing.Name
			}
			if r.Owner == "" {
				r.Owner = existing.Owner
			}
			if r.Description == "" {
				r.Description = existing.Description
			}
		} else {
			added++
		}
		if r.Door == "closed" || r.Door == "password" {
			r.Selected = false
		}
		a.tourRooms[r.RoomID] = r
	}
	if added > 0 && a.discoveryRunning {
		a.discoveryFound += added
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

// parseFlatInfo54 decodes IN 54 (FLATINFO) into a TourRoom.
// Format: ableMove(vl64), door(vl64: 0=open,1=closed,2=password), flatId(vl64),
// owner(str), marker(str), name(str), desc(str), showOwner(vl64), trading(vl64), alert(vl64), maxVisitors(vl64)...
func parseFlatInfo54(data []byte) (TourRoom, bool) {
	_, p1, ok1 := readVL64(data, 0)
	doorCode, p2, ok2 := readVL64(data, p1)
	flatID, p3, ok3 := readVL64(data, p2)
	owner, p4, ok4 := readShockwaveInString(data, p3)
	_, p5, ok5 := readShockwaveInString(data, p4) // marker
	name, p6, ok6 := readShockwaveInString(data, p5)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || flatID <= 0 {
		return TourRoom{}, false
	}
	desc, p7, _ := readShockwaveInString(data, p6)
	maxUsers := 0
	if _, q1, okA := readVL64(data, p7); okA {
		if _, q2, okB := readVL64(data, q1); okB {
			if _, q3, okC := readVL64(data, q2); okC {
				if mv, _, okD := readVL64(data, q3); okD && mv > 0 && mv <= 200 {
					maxUsers = mv
				}
			}
		}
	}
	door := "open"
	if doorCode == 1 {
		door = "closed"
	} else if doorCode == 2 {
		door = "password"
	}
	return TourRoom{
		RoomID:      flatID,
		Name:        strings.TrimSpace(name),
		Owner:       strings.TrimSpace(owner),
		Door:        door,
		UserCount:   0,
		MaxUsers:    maxUsers,
		Description: strings.TrimSpace(desc),
		Selected:    door == "open",
		Status:      "Pending",
	}, true
}

// parseRecommendedRooms351 decodes IN 351 (RECOMMENDED_ROOM_LIST):
// count(vl64), [flatId(vl64), name(str), owner(str), door(str), userCount(vl64), maxUsers(vl64), desc(str)]...
func parseRecommendedRooms351(data []byte) []TourRoom {
	count, cur, ok := readVL64(data, 0)
	if !ok || count <= 0 || count > 200 {
		return nil
	}
	out := make([]TourRoom, 0, count)
	for i := 0; i < count; i++ {
		id, p1, ok1 := readVL64(data, cur)
		name, p2, ok2 := readShockwaveInString(data, p1)
		owner, p3, ok3 := readShockwaveInString(data, p2)
		doorStr, p4, ok4 := readShockwaveInString(data, p3)
		users, p5, ok5 := readVL64(data, p4)
		maxU, p6, ok6 := readVL64(data, p5)
		desc, p7, ok7 := readShockwaveInString(data, p6)
		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 {
			break
		}
		cur = p7
		if id <= 0 {
			continue
		}
		door := strings.ToLower(strings.TrimSpace(doorStr))
		if door == "" {
			door = "open"
		}
		out = append(out, TourRoom{
			RoomID:      id,
			Name:        strings.TrimSpace(name),
			Owner:       strings.TrimSpace(owner),
			Door:        door,
			UserCount:   users,
			MaxUsers:    maxU,
			Description: strings.TrimSpace(desc),
			Selected:    door == "open",
			Status:      "Pending",
		})
	}
	return out
}

func (a *App) saveTourRoomsAsync() {
	a.mu.Lock()
	if a.roomTourPath == "" || a.tourSavePending {
		a.mu.Unlock()
		return
	}
	a.tourSavePending = true
	a.mu.Unlock()

	time.AfterFunc(800*time.Millisecond, func() {
		a.mu.Lock()
		a.tourSavePending = false
		path := a.roomTourPath
		if path == "" {
			a.mu.Unlock()
			return
		}
		list := make([]TourRoom, 0, len(a.tourRooms))
		for _, r := range a.tourRooms {
			list = append(list, r)
		}
		a.mu.Unlock()
		if b, err := json.Marshal(list); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	})
}

// parseFlatResults parses IN 16 / IN 55 (handle_flat_results):
// \r-separated lines of \t-separated columns:
// flatId \t name \t owner \t door \t ... \t usercount \t maxUsers \t description
func parseFlatResults(data []byte) []TourRoom {
	raw := strings.ToValidUTF8(string(data), "")
	raw = strings.ReplaceAll(raw, "\r\n", "\r")
	raw = strings.ReplaceAll(raw, "\n", "\r")
	var out []TourRoom
	for _, line := range strings.Split(raw, "\r") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\x02"))
		if line == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 4 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(cols[0]))
		if err != nil || id <= 0 {
			continue
		}
		name := strings.TrimSpace(cols[1])
		owner := strings.TrimSpace(cols[2])
		door := strings.ToLower(strings.TrimSpace(cols[3]))
		userCount := 0
		maxUsers := 0
		desc := ""
		// Shockwave FLAT_RESULTS column layouts:
		// 9+ cols (with ip+port): [0]id [1]name [2]owner [3]door [4]ip [5]port [6]userCount [7]maxUsers [8]desc
		// 8 cols (Origins):       [0]id [1]name [2]owner [3]door [4]port [5]userCount [6]maxUsers [7]desc
		// 6-7 cols (compact):     [0]id [1]name [2]owner [3]door [4]userCount [5]maxUsers [6]desc
		if len(cols) >= 9 {
			if u, e1 := strconv.Atoi(strings.TrimSpace(cols[6])); e1 == nil {
				if m, e2 := strconv.Atoi(strings.TrimSpace(cols[7])); e2 == nil {
					userCount, maxUsers = u, m
					desc = strings.TrimSpace(cols[8])
				}
			}
		}
		if maxUsers == 0 && len(cols) >= 7 {
			if u, e1 := strconv.Atoi(strings.TrimSpace(cols[5])); e1 == nil {
				if m, e2 := strconv.Atoi(strings.TrimSpace(cols[6])); e2 == nil {
					userCount, maxUsers = u, m
					if len(cols) >= 8 {
						desc = strings.TrimSpace(cols[7])
					}
				}
			}
		}
		if maxUsers == 0 && len(cols) >= 6 {
			userCount, _ = strconv.Atoi(strings.TrimSpace(cols[4]))
			maxUsers, _ = strconv.Atoi(strings.TrimSpace(cols[5]))
			if len(cols) >= 7 {
				desc = strings.TrimSpace(cols[6])
			}
		}
		out = append(out, TourRoom{
			RoomID:      id,
			Name:        name,
			Owner:       owner,
			Door:        door,
			UserCount:   userCount,
			MaxUsers:    maxUsers,
			Description: desc,
			Selected:    door == "" || door == "open",
			Status:      "Pending",
		})
	}
	return out
}

func (a *App) observeTourPacket(dir g.Direction, header uint16, data []byte, at time.Time) {
	if dir != g.In {
		return
	}
	switch header {
	case 16, 55: // FLAT_RESULTS
		rooms := parseFlatResults(data)
		a.upsertDiscoveredTourRooms(rooms)

	case 54: // FLATINFO (from room entry OR Room ID Range scanner)
		if r, ok := parseFlatInfo54(data); ok {
			a.upsertDiscoveredTourRooms([]TourRoom{r})
		}

	case 351: // RECOMMENDED_ROOM_LIST
		rooms := parseRecommendedRooms351(data)
		a.upsertDiscoveredTourRooms(rooms)

	case 32: // ACTIVE_OBJECTS arrived — notify tour waiter if waiting for room load
		a.mu.Lock()
		a.activeObjectsSeq++
		a.mu.Unlock()

	case 131: // FLATNOTALLOWEDTOENTER
		a.mu.Lock()
		a.tourEntryDenied = true
		a.mu.Unlock()
	}
}

func (a *App) isTourRoomRecentlyScannedLocked(r TourRoom, now time.Time) bool {
	if a.tourSkipMinutes <= 0 || r.LastScannedAt <= 0 {
		return false
	}
	return now.Sub(time.Unix(r.LastScannedAt, 0)) < time.Duration(a.tourSkipMinutes)*time.Minute
}

func (a *App) SetTourSkipMinutes(minutes int) {
	if minutes < 0 {
		minutes = 0
	}
	a.mu.Lock()
	a.tourSkipMinutes = minutes
	a.mu.Unlock()
}

// ResetTourScans clears last-scanned timestamps so all selected rooms are eligible to be scanned again.
func (a *App) ResetTourScans() {
	a.mu.Lock()
	for id, r := range a.tourRooms {
		r.LastScanned = ""
		r.LastScannedAt = 0
		if r.Door != "closed" && r.Door != "password" {
			r.Status = "Pending"
		}
		a.tourRooms[id] = r
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) GetTourState() TourState {
	a.mu.RLock()
	defer a.mu.RUnlock()

	now := time.Now()
	rooms := make([]TourRoom, 0, len(a.tourRooms))
	sel := 0
	due := 0
	for _, r := range a.tourRooms {
		if r.Selected {
			sel++
			if r.Door != "closed" && r.Door != "password" && !a.isTourRoomRecentlyScannedLocked(r, now) {
				due++
			}
		}
		rooms = append(rooms, r)
	}
	sort.Slice(rooms, func(i, j int) bool {
		if rooms[i].Selected != rooms[j].Selected {
			return rooms[i].Selected
		}
		if rooms[i].UserCount != rooms[j].UserCount {
			return rooms[i].UserCount > rooms[j].UserCount
		}
		return strings.ToLower(rooms[i].Name) < strings.ToLower(rooms[j].Name)
	})

	return TourState{
		Rooms:            rooms,
		TotalCount:       len(rooms),
		SelectedCnt:      sel,
		DueCount:         due,
		SkipMinutes:      a.tourSkipMinutes,
		Running:          a.tourRunning,
		StatusText:       a.tourStatusText,
		DiscoveryRunning: a.discoveryRunning,
		DiscoveryDone:    a.discoveryDone,
		DiscoveryTotal:   a.discoveryTotal,
		DiscoveryFound:   a.discoveryFound,
		DiscoveryLabel:   a.discoveryLabel,
		IDScanStart:      a.idScanStart,
		IDScanCursor:     a.idScanCursor,
	}
}

func (a *App) SearchMarketRooms(keywords string) error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	raw := strings.TrimSpace(keywords)
	if raw == "" {
		raw = "market, shop, trade, rare, swap, stall"
	}
	var terms []string
	for _, p := range strings.Split(raw, ",") {
		t := strings.TrimSpace(p)
		if t != "" {
			terms = append(terms, t)
		}
	}
	if len(terms) == 0 {
		return fmt.Errorf("enter at least one keyword")
	}

	go func() {
		// Also fetch busy/popular rooms
		a.ext.Send(g.Out.Id("PW_SBUSYF"))
		time.Sleep(300 * time.Millisecond)
		for _, term := range terms {
			if a.ext == nil {
				return
			}
			a.ext.Send(g.Out.Id("PW_SRCHF"), []byte(term))
			time.Sleep(380 * time.Millisecond)
		}
	}()
	return nil
}

// resetRoomTransitionStateLocked cancels any pending room-entry fallback or
// background probe suppression so normal room joining works immediately after Stop.
func (a *App) resetRoomTransitionStateLocked() {
	a.pendingGotoGen++
	a.pendingGotoRoomID = 0
	a.lastGoRoomID = 0
	a.tourEntryDenied = false
	a.probedFlatIDs = make(map[int]time.Time)
	a.pendingOpenRoomID = 0
	a.pendingOpenStallID = 0
}

// StopRoomDiscovery cancels any in-progress Deep Sweep, Owner Crawl, or Room ID Range scan
// and resets all room-transition/probe suppression state cleanly.
func (a *App) StopRoomDiscovery() {
	a.mu.Lock()
	a.discoveryGen++
	a.discoveryRunning = false
	startID := a.idScanStart
	lastID := a.idScanCursor
	a.resetRoomTransitionStateLocked()
	a.mu.Unlock()
	a.StopStallScan()
	if lastID > 0 {
		a.saveIDScanCursorAsync(startID, lastID)
	}
}

// DeepSearchRooms runs a comprehensive Navigator sweep (Popular, Favorites, Own, Recommended,
// 45+ market/trade keywords, and a-z + 0-9 via SRCHF) to discover hundreds of empty and active rooms.
func (a *App) DeepSearchRooms() (int, error) {
	if a.ext == nil {
		return 0, fmt.Errorf("not connected to G-Earth")
	}

	terms := []string{
		"market", "shop", "trade", "rare", "swap", "stall",
		"buy", "sell", "b>", "s>", "store", "mart", "mall", "bazaar",
		"hc", "norm", "furni", "deal", "cheap", "coin", "credit",
		"dice", "casino", "dono", "giveaway", "storage", "vault",
		"club", "boutique", "exchange", "plaza", "mega", "mini",
		"sale", "reduced", "restocked", "tele", "maze", "bank",
		"gold", "amber", "dragon", "pillow", "throne", "petal", "para",
	}
	for c := 'a'; c <= 'z'; c++ {
		terms = append(terms, string(c))
	}
	for c := '0'; c <= '9'; c++ {
		terms = append(terms, string(c))
	}

	a.mu.Lock()
	a.discoveryGen++
	gen := a.discoveryGen
	a.discoveryRunning = true
	a.discoveryDone = 0
	a.discoveryTotal = len(terms) + 4
	a.discoveryFound = 0
	a.discoveryLabel = "Deep Sweep"
	a.mu.Unlock()

	go func() {
		defer recoverAndReport("DeepSearchRooms")
		defer func() {
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryRunning = false
			}
			a.mu.Unlock()
		}()

		isActive := func() bool {
			a.mu.RLock()
			ok := a.discoveryGen == gen && a.ext != nil
			a.mu.RUnlock()
			return ok
		}
		bump := func() {
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryDone++
			}
			a.mu.Unlock()
		}

		// 1. Popular, Favorites, Own, Recommended
		for _, hdr := range []string{"PW_SBUSYF", "PW_GETFVRF", "PW_SUSERF", "PW_GET_RECOMMENDED"} {
			if !isActive() {
				return
			}
			a.ext.Send(g.Out.Id(hdr))
			bump()
			time.Sleep(280 * time.Millisecond)
		}

		// 2. SRCHF keyword + A-Z + 0-9 sweep
		for _, term := range terms {
			if !isActive() {
				return
			}
			a.ext.Send(g.Out.Id("PW_SRCHF"), []byte(term))
			bump()
			time.Sleep(350 * time.Millisecond)
		}
	}()

	return len(terms) + 4, nil
}

// CrawlKnownOwners queries SRCHF for every unique room owner already known from
// Room Finder, Market Watcher, or the current room to discover all of their other (often empty) rooms.
func (a *App) CrawlKnownOwners() (int, error) {
	if a.ext == nil {
		return 0, fmt.Errorf("not connected to G-Earth")
	}

	a.mu.RLock()
	seen := make(map[string]bool)
	var owners []string
	addOwner := func(name string) {
		n := strings.TrimSpace(name)
		if n == "" || len(n) < 2 {
			return
		}
		low := strings.ToLower(n)
		if seen[low] {
			return
		}
		seen[low] = true
		owners = append(owners, n)
	}
	for _, r := range a.tourRooms {
		addOwner(r.Owner)
	}
	for _, m := range a.marketRecords {
		addOwner(m.RoomOwner)
	}
	for _, u := range a.roomUsers {
		if u.Kind == "" || u.Kind == "user" {
			addOwner(u.Username)
		}
	}
	a.mu.RUnlock()

	if len(owners) == 0 {
		return 0, fmt.Errorf("no known room owners yet — run Deep Sweep or Find Rooms first")
	}
	sort.Strings(owners)

	a.mu.Lock()
	a.discoveryGen++
	gen := a.discoveryGen
	a.discoveryRunning = true
	a.discoveryDone = 0
	a.discoveryTotal = len(owners)
	a.discoveryFound = 0
	a.discoveryLabel = "Owner Crawl"
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryRunning = false
			}
			a.mu.Unlock()
		}()
		for idx, owner := range owners {
			a.mu.RLock()
			ok := a.discoveryGen == gen && a.ext != nil
			a.mu.RUnlock()
			if !ok {
				return
			}
			a.ext.Send(g.Out.Id("PW_SRCHF"), []byte(owner))
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryDone = idx + 1
			}
			a.mu.Unlock()
			time.Sleep(350 * time.Millisecond)
		}
	}()

	return len(owners), nil
}

// visitAndScanSingleTourRoom enters room.RoomID, waits for ACTIVE_OBJECTS(32),
// scans any market stands inside, and updates its TourRoom status.
// Returns false if cancelled mid-flight.
func (a *App) visitAndScanSingleTourRoom(room TourRoom, isCancelled func() bool, setStatus func(string)) bool {
	if isCancelled() {
		return false
	}
	a.mu.Lock()
	prevSeq := a.activeObjectsSeq
	a.tourEntryDenied = false
	if a.probedFlatIDs != nil {
		delete(a.probedFlatIDs, room.RoomID)
	}
	if cur, ok := a.tourRooms[room.RoomID]; ok {
		cur.Status = "Entering…"
		a.tourRooms[room.RoomID] = cur
	}
	a.mu.Unlock()
	if setStatus != nil {
		setStatus(fmt.Sprintf("Entering %s (#%d)…", room.Name, room.RoomID))
	}

	_ = a.GoToRoom(room.RoomID)

	loaded := false
	denied := false
	deadline := time.Now().Add(6500 * time.Millisecond)
	for time.Now().Before(deadline) {
		time.Sleep(150 * time.Millisecond)
		if isCancelled() {
			return false
		}
		a.mu.RLock()
		seqNow := a.activeObjectsSeq
		isDenied := a.tourEntryDenied
		a.mu.RUnlock()
		if isDenied {
			denied = true
			break
		}
		if seqNow != prevSeq {
			loaded = true
			break
		}
	}

	if denied || !loaded {
		reason := "Skipped (timeout/locked)"
		if denied {
			reason = "Skipped (not allowed)"
		}
		a.mu.Lock()
		if cur, ok := a.tourRooms[room.RoomID]; ok {
			cur.Status = reason
			cur.LastScanned = time.Now().Format("15:04:05")
			cur.LastScannedAt = time.Now().Unix()
			if denied {
				cur.Door = "closed"
				cur.Selected = false
			}
			a.tourRooms[room.RoomID] = cur
		}
		a.mu.Unlock()
		a.saveTourRoomsAsync()
		time.Sleep(1000 * time.Millisecond)
		return !isCancelled()
	}

	time.Sleep(450 * time.Millisecond)
	if isCancelled() {
		return false
	}

	a.mu.RLock()
	stallCount := 0
	for _, f := range a.roomFurni {
		if f.IsMarketStall {
			stallCount++
		}
	}
	a.mu.RUnlock()

	if stallCount == 0 {
		a.mu.Lock()
		if cur, ok := a.tourRooms[room.RoomID]; ok {
			cur.Status = "Done (0 stands)"
			cur.StandsFound = 0
			cur.LastScanned = time.Now().Format("15:04:05")
			cur.LastScannedAt = time.Now().Unix()
			a.tourRooms[room.RoomID] = cur
		}
		a.mu.Unlock()
		a.saveTourRoomsAsync()
		time.Sleep(1400 * time.Millisecond)
		return !isCancelled()
	}

	if setStatus != nil {
		setStatus(fmt.Sprintf("Scanning %d stands in %s…", stallCount, room.Name))
	}
	a.mu.Lock()
	if cur, ok := a.tourRooms[room.RoomID]; ok {
		cur.Status = fmt.Sprintf("Scanning %d stands…", stallCount)
		cur.StandsFound = stallCount
		a.tourRooms[room.RoomID] = cur
	}
	a.mu.Unlock()

	if err := a.ScanRoomStalls(); err == nil {
		for {
			time.Sleep(250 * time.Millisecond)
			if isCancelled() {
				a.StopStallScan()
				return false
			}
			a.mu.RLock()
			stillScanning := a.scanningStalls
			a.mu.RUnlock()
			if !stillScanning {
				break
			}
		}
	}

	a.mu.Lock()
	if cur, ok := a.tourRooms[room.RoomID]; ok {
		cur.Status = fmt.Sprintf("Done (%d stands)", stallCount)
		cur.StandsFound = stallCount
		cur.LastScanned = time.Now().Format("15:04:05")
		cur.LastScannedAt = time.Now().Unix()
		a.tourRooms[room.RoomID] = cur
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
	time.Sleep(1600 * time.Millisecond)
	return !isCancelled()
}

func (a *App) saveIDScanCursorAsync(startID int, lastID int) {
	a.mu.RLock()
	path := a.idScanCursorPath
	a.mu.RUnlock()
	if path == "" || lastID <= 0 {
		return
	}
	if startID <= 0 {
		startID = 1
	}
	go func() {
		if b, err := json.Marshal(struct {
			StartID int `json:"startId"`
			LastID  int `json:"lastId"`
		}{StartID: startID, LastID: lastID}); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	}()
}

// ScanRoomIDRange probes room IDs starting at startID (0 starts at 1) up to endID
// (0 = continuous unlimited scan until Stop Discovery is clicked) using OUT 21 (GETFLATINFO).
// When visitNew is true, whenever a brand-new open room is found it pauses probing,
// enters & scans all market stands inside that room, then resumes probing.
func (a *App) ScanRoomIDRange(startID int, endID int, visitNew bool) (int, error) {
	if a.ext == nil {
		return 0, fmt.Errorf("not connected to G-Earth")
	}
	if startID <= 0 {
		startID = 1
	}
	unlimited := endID <= 0
	if !unlimited && endID < startID {
		return 0, fmt.Errorf("invalid room ID range (%d to %d)", startID, endID)
	}
	total := 0
	if !unlimited {
		total = endID - startID + 1
	}
	if visitNew {
		a.StopAutoTour()
	}

	rangeDesc := fmt.Sprintf("%d–∞", startID)
	if !unlimited {
		rangeDesc = fmt.Sprintf("%d–%d", startID, endID)
	}
	baseLabel := fmt.Sprintf("ID Scan %s", rangeDesc)
	if visitNew {
		baseLabel = fmt.Sprintf("Hunt & Visit %s", rangeDesc)
	}

	a.mu.Lock()
	a.discoveryGen++
	gen := a.discoveryGen
	a.discoveryRunning = true
	a.discoveryDone = 0
	a.discoveryTotal = total
	a.discoveryFound = 0
	a.discoveryLabel = baseLabel
	a.idScanStart = startID
	if a.probedFlatIDs == nil {
		a.probedFlatIDs = make(map[int]time.Time)
	}
	a.mu.Unlock()

	go func() {
		defer recoverAndReport("ScanRoomIDRange")
		lastProbed := startID - 1
		defer func() {
			if lastProbed > 0 {
				a.saveIDScanCursorAsync(startID, lastProbed)
			}
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryRunning = false
				a.discoveryLabel = baseLabel
				a.probedFlatIDs = make(map[int]time.Time)
			}
			a.mu.Unlock()
		}()
		isCancelled := func() bool {
			a.mu.RLock()
			c := a.discoveryGen != gen || a.ext == nil
			a.mu.RUnlock()
			return c
		}
		for id := startID; unlimited || id <= endID; id++ {
			a.mu.Lock()
			ok := a.discoveryGen == gen && a.ext != nil
			_, alreadyKnown := a.tourRooms[id]
			if ok {
				a.probedFlatIDs[id] = time.Now()
				if len(a.probedFlatIDs) > 256 {
					cutoff := time.Now().Add(-15 * time.Second)
					for k, t := range a.probedFlatIDs {
						if t.Before(cutoff) {
							delete(a.probedFlatIDs, k)
						}
					}
				}
			}
			a.mu.Unlock()
			if !ok {
				return
			}
			a.ext.Send(g.Out.Id("PW_GETFLATINFO"), []byte(strconv.Itoa(id)))
			lastProbed = id
			a.mu.Lock()
			if a.discoveryGen == gen {
				a.discoveryDone = id - startID + 1
				a.idScanCursor = id
			}
			a.mu.Unlock()
			if id%10 == 0 {
				a.saveIDScanCursorAsync(startID, id)
			}
			time.Sleep(280 * time.Millisecond)

			if visitNew && !alreadyKnown && !isCancelled() {
				a.mu.RLock()
				foundRoom, exists := a.tourRooms[id]
				a.mu.RUnlock()
				if exists && foundRoom.LastScanned == "" && (foundRoom.Door == "" || foundRoom.Door == "open") {
					okContinue := a.visitAndScanSingleTourRoom(foundRoom, isCancelled, func(msg string) {
						a.mu.Lock()
						if a.discoveryGen == gen {
							a.discoveryLabel = msg
						}
						a.mu.Unlock()
					})
					if !okContinue {
						return
					}
					a.mu.Lock()
					if a.discoveryGen == gen {
						a.discoveryLabel = baseLabel
					}
					a.mu.Unlock()
				}
			}
		}
	}()

	return total, nil
}

func (a *App) AddTourRoomManual(roomID int, name string) error {
	if roomID <= 0 {
		return fmt.Errorf("enter a valid room ID")
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = fmt.Sprintf("Room #%d", roomID)
	}
	a.mu.Lock()
	a.tourRooms[roomID] = TourRoom{
		RoomID:   roomID,
		Name:     cleanName,
		Door:     "open",
		Selected: true,
		Status:   "Pending",
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
	return nil
}

func (a *App) RemoveTourRoom(roomID int) {
	a.mu.Lock()
	delete(a.tourRooms, roomID)
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) SetTourRoomSelected(roomID int, selected bool) {
	a.mu.Lock()
	if r, ok := a.tourRooms[roomID]; ok {
		if selected && (r.Door == "closed" || r.Door == "password") {
			r.Selected = false
		} else {
			r.Selected = selected
		}
		a.tourRooms[roomID] = r
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) SelectTourRoomsBulk(roomIDs []int, selected bool) {
	a.mu.Lock()
	for _, id := range roomIDs {
		if r, ok := a.tourRooms[id]; ok {
			if selected && (r.Door == "closed" || r.Door == "password") {
				r.Selected = false
			} else {
				r.Selected = selected
			}
			a.tourRooms[id] = r
		}
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) ClearTourRooms() {
	a.mu.Lock()
	a.tourGen++
	a.tourRunning = false
	a.tourStatusText = ""
	a.tourRooms = make(map[int]TourRoom)
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) StopAutoTour() {
	a.mu.Lock()
	a.tourGen++
	a.tourRunning = false
	a.tourStatusText = "Tour stopped"
	a.resetRoomTransitionStateLocked()
	a.mu.Unlock()
	a.StopStallScan()
}

// StartAutoTour hops through every checked room in the tour list, waits for each
// room to load, silently scans every market stand inside, and advances until done.
func (a *App) StartAutoTour() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}
	a.StopRoomDiscovery()

	a.mu.Lock()
	now := time.Now()
	var queue []TourRoom
	skippedRecent := 0
	for _, r := range a.tourRooms {
		if !r.Selected {
			continue
		}
		if r.Door == "closed" || r.Door == "password" {
			r.Selected = false
			r.Status = "Skipped (" + r.Door + ")"
			a.tourRooms[r.RoomID] = r
			continue
		}
		if a.isTourRoomRecentlyScannedLocked(r, now) {
			skippedRecent++
			continue
		}
		queue = append(queue, r)
	}
	if len(queue) == 0 {
		a.mu.Unlock()
		if skippedRecent > 0 {
			return fmt.Errorf("all %d selected rooms were already scanned recently (change 'Skip recent' or click Reset Scans)", skippedRecent)
		}
		return fmt.Errorf("no open rooms selected for tour")
	}
	sort.Slice(queue, func(i, j int) bool {
		return strings.ToLower(queue[i].Name) < strings.ToLower(queue[j].Name)
	})
	a.tourGen++
	myGen := a.tourGen
	a.tourRunning = true
	a.tourStatusText = fmt.Sprintf("Starting tour (%d rooms)…", len(queue))
	a.mu.Unlock()

	go func() {
		defer recoverAndReport("StartAutoTour")
		total := len(queue)
		for idx, room := range queue {
			a.mu.Lock()
			if a.tourGen != myGen {
				a.mu.Unlock()
				return
			}
			prevSeq := a.activeObjectsSeq
			a.tourEntryDenied = false
			a.tourStatusText = fmt.Sprintf("Room %d/%d: Entering %s…", idx+1, total, room.Name)
			if cur, ok := a.tourRooms[room.RoomID]; ok {
				cur.Status = "Entering…"
				a.tourRooms[room.RoomID] = cur
			}
			a.mu.Unlock()

			// Enter room
			_ = a.GoToRoom(room.RoomID)

			// Wait up to 6.5s for ACTIVE_OBJECTS(32) to load (or entry denied)
			loaded := false
			denied := false
			deadline := time.Now().Add(6500 * time.Millisecond)
			for time.Now().Before(deadline) {
				time.Sleep(150 * time.Millisecond)
				a.mu.RLock()
				cancelled := a.tourGen != myGen
				seqNow := a.activeObjectsSeq
				isDenied := a.tourEntryDenied
				a.mu.RUnlock()
				if cancelled {
					return
				}
				if isDenied {
					denied = true
					break
				}
				if seqNow != prevSeq {
					loaded = true
					break
				}
			}

			if denied || !loaded {
				reason := "Skipped (timeout/locked)"
				if denied {
					reason = "Skipped (not allowed)"
				}
				a.mu.Lock()
				if cur, ok := a.tourRooms[room.RoomID]; ok {
					cur.Status = reason
					cur.LastScanned = time.Now().Format("15:04:05")
					cur.LastScannedAt = time.Now().Unix()
					if denied {
						cur.Door = "closed"
						cur.Selected = false
					}
					a.tourRooms[room.RoomID] = cur
				}
				a.mu.Unlock()
				a.saveTourRoomsAsync()
				time.Sleep(1200 * time.Millisecond)
				continue
			}

			// Brief settle for FLATINFO(54)
			time.Sleep(450 * time.Millisecond)

			// Count stalls in this room
			a.mu.RLock()
			stallCount := 0
			for _, f := range a.roomFurni {
				if f.IsMarketStall {
					stallCount++
				}
			}
			cancelled := a.tourGen != myGen
			a.mu.RUnlock()
			if cancelled {
				return
			}

			if stallCount == 0 {
				a.mu.Lock()
				if cur, ok := a.tourRooms[room.RoomID]; ok {
					cur.Status = "Done (0 stands)"
					cur.StandsFound = 0
					cur.LastScanned = time.Now().Format("15:04:05")
					cur.LastScannedAt = time.Now().Unix()
					a.tourRooms[room.RoomID] = cur
				}
				a.mu.Unlock()
				a.saveTourRoomsAsync()
				time.Sleep(1800 * time.Millisecond)
				continue
			}

			// Scan all stands in this room and wait for ScanRoomStalls() to finish
			a.mu.Lock()
			a.tourStatusText = fmt.Sprintf("Room %d/%d: Scanning %d stands in %s…", idx+1, total, stallCount, room.Name)
			if cur, ok := a.tourRooms[room.RoomID]; ok {
				cur.Status = fmt.Sprintf("Scanning %d stands…", stallCount)
				cur.StandsFound = stallCount
				a.tourRooms[room.RoomID] = cur
			}
			a.mu.Unlock()

			if err := a.ScanRoomStalls(); err == nil {
				for {
					time.Sleep(250 * time.Millisecond)
					a.mu.RLock()
					cancelled := a.tourGen != myGen
					stillScanning := a.scanningStalls
					a.mu.RUnlock()
					if cancelled {
						a.StopStallScan()
						return
					}
					if !stillScanning {
						break
					}
				}
			}

			a.mu.Lock()
			if cur, ok := a.tourRooms[room.RoomID]; ok {
				cur.Status = fmt.Sprintf("Done (%d stands)", stallCount)
				cur.StandsFound = stallCount
				cur.LastScanned = time.Now().Format("15:04:05")
				cur.LastScannedAt = time.Now().Unix()
				a.tourRooms[room.RoomID] = cur
			}
			a.mu.Unlock()
			a.saveTourRoomsAsync()

			// Polite cooldown before hopping to the next room
			if idx+1 < total {
				a.mu.Lock()
				a.tourStatusText = fmt.Sprintf("Room %d/%d done — next room shortly…", idx+1, total)
				a.mu.Unlock()
				time.Sleep(2200 * time.Millisecond)
			}
		}

		a.mu.Lock()
		if a.tourGen == myGen {
			a.tourRunning = false
			a.tourStatusText = fmt.Sprintf("Tour complete (%d rooms)", total)
		}
		a.mu.Unlock()
		a.saveTourRoomsAsync()
	}()
	return nil
}
