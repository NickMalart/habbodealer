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
	Running     bool       `json:"running"`
	StatusText  string     `json:"statusText"`
}

func (a *App) initRoomTour() {
	dir := bobbaDataDir()
	path := filepath.Join(dir, "room_tour.local.json")
	a.mu.Lock()
	a.roomTourPath = path
	if a.tourSkipMinutes == 0 {
		a.tourSkipMinutes = 30
	}
	if a.tourRooms == nil {
		a.tourRooms = make(map[int]TourRoom)
	}
	a.mu.Unlock()

	if b, err := os.ReadFile(path); err == nil {
		var loaded []TourRoom
		if json.Unmarshal(b, &loaded) == nil {
			now := time.Now()
			a.mu.Lock()
			for _, r := range loaded {
				if r.RoomID > 0 {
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
	h.Add("PW_SRCHF", g.Header{Dir: g.Out, Value: 17})
}

func (a *App) saveTourRoomsAsync() {
	a.mu.RLock()
	path := a.roomTourPath
	if path == "" {
		a.mu.RUnlock()
		return
	}
	list := make([]TourRoom, 0, len(a.tourRooms))
	for _, r := range a.tourRooms {
		list = append(list, r)
	}
	a.mu.RUnlock()

	go func() {
		if b, err := json.Marshal(list); err == nil {
			_ = os.WriteFile(path, b, 0600)
		}
	}()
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
		if len(rooms) == 0 {
			return
		}
		a.mu.Lock()
		for _, r := range rooms {
			if existing, ok := a.tourRooms[r.RoomID]; ok {
				// Preserve user's selection and scan history
				r.Selected = existing.Selected
				r.Status = existing.Status
				r.StandsFound = existing.StandsFound
				r.LastScanned = existing.LastScanned
				r.LastScannedAt = existing.LastScannedAt
			}
			a.tourRooms[r.RoomID] = r
		}
		a.mu.Unlock()
		a.saveTourRoomsAsync()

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
		Rooms:       rooms,
		TotalCount:  len(rooms),
		SelectedCnt: sel,
		DueCount:    due,
		SkipMinutes: a.tourSkipMinutes,
		Running:     a.tourRunning,
		StatusText:  a.tourStatusText,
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
		r.Selected = selected
		a.tourRooms[roomID] = r
	}
	a.mu.Unlock()
	a.saveTourRoomsAsync()
}

func (a *App) SelectTourRoomsBulk(roomIDs []int, selected bool) {
	a.mu.Lock()
	for _, id := range roomIDs {
		if r, ok := a.tourRooms[id]; ok {
			r.Selected = selected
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
	a.mu.Unlock()
	a.StopStallScan()
}

// StartAutoTour hops through every checked room in the tour list, waits for each
// room to load, silently scans every market stand inside, and advances until done.
func (a *App) StartAutoTour() error {
	if a.ext == nil {
		return fmt.Errorf("not connected to G-Earth")
	}

	a.mu.Lock()
	now := time.Now()
	var queue []TourRoom
	skippedRecent := 0
	for _, r := range a.tourRooms {
		if !r.Selected {
			continue
		}
		if r.Door == "closed" || r.Door == "password" {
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
