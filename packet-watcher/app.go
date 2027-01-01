package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	g "xabbo.b7c.io/goearth"
)

const historyLimit = 2000

// Status describes the current G-Earth connection and capture state.
type Status struct {
	Connected     bool   `json:"connected"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Client        string `json:"client"`
	Paused        bool   `json:"paused"`
	TotalCaptured uint64 `json:"totalCaptured"`
	Stored        int    `json:"stored"`
	LastError     string `json:"lastError"`
}

// App owns the extension connection and the bounded in-memory packet history.
type App struct {
	ctx context.Context
	ext *g.Ext

	mu            sync.RWMutex
	history       []capturedPacket
	overwrite     int
	nextID        uint64
	totalCaptured uint64
	paused        bool
	connected     bool
	host          string
	port          int
	client        string
	lastError     string

	roomUsers     map[int]RoomUser
	selfAccountID int
	selfUsername  string
	chatFeed      []FeedEntry
	nextFeedID    uint64
	tradeState    TradeState

	currentRoom            RoomInfo
	currencies             CurrencyState
	inventory              map[int]InventoryItem
	roomFurni              map[string]RoomFurniItem
	furniCatalog           map[string]FurniCatalogItem
	furniCatalogPath       string
	stallResultsByClass    map[string]StallLookupResult
	stallLookupSeq         uint64
	furniStallScanGen      uint64
	furniStallScanDone     int
	furniStallScanTotal    int
	pendingFindStallRoomID   int
	pendingFindStallClass    string
	pendingStallLookupRoomID int
	pendingStallLookupClass  string
	pendingStallLookupKind   string
	pendingStallLookupObjID  string
	bannedUsers            []BannedUser
	watchlist              []string
	modAlerts              []string
	marketRecords          []MarketOfferRecord
	lastMarketStallID      int
	lastMarketStallName    string
	pendingOpenRoomID      int
	pendingOpenStallID     int
	pendingGotoRoomID      int
	pendingGotoGen         uint64
	lastGoRoomID           int
	lastGoRoomAt           time.Time
	lastAutoRemovedMsg     string
	lastAutoRemovedSeq     uint64
	autoScanStalls         bool
	scanningStalls         bool
	scanStatusText         string
	scanGen                uint64
	silentScanStalls       map[int]bool
	bobbaCachePath         string
	marketRecordsPath      string
	archivedFlipsPath      string
	archivedFlips          map[string]bool
	bobbaCache             map[string]BobbaCacheEntry
	bobbaScanMu            sync.Mutex
	roomTourPath           string
	tourRooms              map[int]TourRoom
	tourRunning            bool
	tourStatusText         string
	tourSkipMinutes        int
	tourGen                uint64
	activeObjectsSeq       uint64
	tourEntryDenied        bool
	discoveryGen           uint64
	discoveryRunning       bool
	discoveryDone          int
	discoveryTotal         int
	discoveryFound         int
	discoveryLabel         string
	probedFlatIDs          map[int]time.Time
	tourSavePending        bool
	furniSavePending       bool
	idScanCursorPath       string
	idScanStart            int
	idScanCursor           int
	activity               ActivityState
	tasks                  TasksState
	messengerLog           []MessengerEntry
}

func NewApp(ext *g.Ext) *App {
	return &App{
		ext:                 ext,
		history:             make([]capturedPacket, 0, historyLimit),
		nextID:              1,
		lastError:           "",
		roomUsers:           make(map[int]RoomUser),
		inventory:           make(map[int]InventoryItem),
		roomFurni:           make(map[string]RoomFurniItem),
		furniCatalog:        make(map[string]FurniCatalogItem),
		stallResultsByClass: make(map[string]StallLookupResult),
		silentScanStalls:    make(map[int]bool),
		bobbaCache:          make(map[string]BobbaCacheEntry),
		archivedFlips:       make(map[string]bool),
		tourRooms:           make(map[int]TourRoom),
		tradeState:          TradeState{Status: "No active trade"},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.initBobba()
	a.initRoomTour()
	go a.runExt()
}

func (a *App) setupExt() {
	a.registerActionHeaders()
	a.registerSuiteHeaders()
	a.registerTourHeaders()

	a.ext.Activated(func() {
		if a.ctx != nil {
			wailsruntime.WindowShow(a.ctx)
		}
	})

	a.ext.Connected(func(e g.ConnectArgs) {
		client := strings.TrimSpace(fmt.Sprintf("%s %s", e.Client.Identifier, e.Client.Version))
		if e.Client.Type != "" {
			client = strings.TrimSpace(fmt.Sprintf("%s [%s]", client, e.Client.Type))
		}

		a.mu.Lock()
		a.connected = true
		a.host = e.Host
		a.port = e.Port
		a.client = client
		a.lastError = ""
		a.mu.Unlock()
	})

	a.ext.Disconnected(func() {
		a.mu.Lock()
		a.connected = false
		a.host = ""
		a.port = 0
		a.client = ""
		a.mu.Unlock()
	})

	a.ext.InterceptAll(a.handlePacket)
}

func (a *App) runExt() {
	defer recoverAndReport("runExt")
	err := a.ext.RunE()

	a.mu.Lock()
	a.connected = false
	a.host = ""
	a.port = 0
	a.client = ""
	if err != nil {
		a.lastError = err.Error()
	}
	a.mu.Unlock()

	if err != nil {
		log.Printf("G-Earth extension stopped: %v", err)
	}
}

func (a *App) GetStatus() Status {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.statusLocked()
}

func (a *App) statusLocked() Status {
	return Status{
		Connected:     a.connected,
		Host:          a.host,
		Port:          a.port,
		Client:        a.client,
		Paused:        a.paused,
		TotalCaptured: a.totalCaptured,
		Stored:        len(a.history),
		LastError:     a.lastError,
	}
}

func (a *App) TogglePaused() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.paused = !a.paused
	return a.statusLocked()
}

func (a *App) SetPaused(paused bool) Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.paused = paused
	return a.statusLocked()
}

// ClearPackets clears visible history but keeps IDs monotonic so polling clients
// cannot receive pre-clear packets again.
func (a *App) ClearPackets() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.history = make([]capturedPacket, 0, historyLimit)
	a.overwrite = 0
	return a.statusLocked()
}
