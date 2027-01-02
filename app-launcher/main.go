package main

import (
	"bufio"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// 笏笏 Build target definitions 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

type buildTarget struct {
	ID         string
	Name       string
	SrcDir     string   // relative to workspace root ("." = root itself)
	BuildType  string   // "wails" | "go"
	CleanPaths []string // relative to workspace root, deleted before each build
	OutExe     string   // relative to workspace root, expected output path
}

func knownBuildTargets() []buildTarget {
	return []buildTarget{
		{
			ID:        "roll-origins",
			Name:      "roll-origins",
			SrcDir:    ".",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("build", "bin", "roll-origins.exe"),
				// also wipe old name if it lingers
				filepath.Join("build", "bin", "Gamba-Suite.exe"),
			},
			OutExe: filepath.Join("build", "bin", "roll-origins.exe"),
		},
		{
			ID:        "wave-timer",
			Name:      "Wave Timer",
			SrcDir:    "wave-timer-app",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("wave-timer-app", "build", "bin", "wave-timer-app.exe"),
				filepath.Join("wave-timer-app", "wave-timer-app.exe"),
				filepath.Join("wave-timer-app", "wave-timer.exe"),
			},
			OutExe: filepath.Join("wave-timer-app", "build", "bin", "wave-timer-app.exe"),
		},
		{
			ID:        "packet-watcher",
			Name:      "Packet Watcher",
			SrcDir:    "packet-watcher",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("packet-watcher", "build", "bin", "packet-watcher.exe"),
				filepath.Join("packet-watcher", "packet-watcher.exe"),
			},
			OutExe: filepath.Join("packet-watcher", "build", "bin", "packet-watcher.exe"),
		},
		{
			ID:        "trade-tracker",
			Name:      "Trade Tracker",
			SrcDir:    "trade-tracker",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("trade-tracker", "build", "bin", "trade-tracker.exe"),
				filepath.Join("trade-tracker", "trade-tracker.exe"),
			},
			OutExe: filepath.Join("trade-tracker", "build", "bin", "trade-tracker.exe"),
		},
		{
			ID:        "free-raffle-bot",
			Name:      "Free Raffle Bot",
			SrcDir:    "free-raffle-bot",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("free-raffle-bot", "build", "bin", "free-raffle-bot.exe"),
				filepath.Join("free-raffle-bot", "free-raffle-bot.exe"),
			},
			OutExe: filepath.Join("free-raffle-bot", "build", "bin", "free-raffle-bot.exe"),
		},
		{
			ID:        "winner-picker",
			Name:      "Winner Picker",
			SrcDir:    "winner-picker",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("winner-picker", "build", "bin", "winner-picker.exe"),
				filepath.Join("winner-picker", "winner-picker.exe"),
			},
			OutExe: filepath.Join("winner-picker", "build", "bin", "winner-picker.exe"),
		},
		{
			ID:        "casino-statistics",
			Name:      "Casino Statistics",
			SrcDir:    "casino-statistics",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("casino-statistics", "build", "bin", "casino-statistics.exe"),
				filepath.Join("casino-statistics", "casino-statistics.exe"),
			},
			OutExe: filepath.Join("casino-statistics", "build", "bin", "casino-statistics.exe"),
		},
		{
			ID:        "auto-payout",
			Name:      "Auto Payout Bot",
			SrcDir:    "auto-payout",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("auto-payout", "build", "bin", "auto-payout.exe"),
				filepath.Join("auto-payout", "auto-payout.exe"),
			},
			OutExe: filepath.Join("auto-payout", "build", "bin", "auto-payout.exe"),
		},
		{
			ID:        "pickup-drop",
			Name:      "Pickup-Drop",
			SrcDir:    "pickup-drop",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("pickup-drop", "build", "bin", "pickup-drop.exe"),
				filepath.Join("pickup-drop", "pickup-drop.exe"),
			},
			OutExe: filepath.Join("pickup-drop", "build", "bin", "pickup-drop.exe"),
		},
		{
			ID:        "anniversary-bot",
			Name:      "Anniversary Bot",
			SrcDir:    "anniversary-event",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("anniversary-event", "build", "bin", "anniversary-bot.exe"),
				filepath.Join("anniversary-event", "anniversary-bot.exe"),
			},
			OutExe: filepath.Join("anniversary-event", "build", "bin", "anniversary-bot.exe"),
		},
		{
			ID:        "exit-building",
			Name:      "Exit-Building",
			SrcDir:    "exit-building",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("exit-building", "build", "bin", "exit-building.exe"),
				filepath.Join("exit-building", "exit-building.exe"),
			},
			OutExe: filepath.Join("exit-building", "build", "bin", "exit-building.exe"),
		},
		{
			ID:        "multipurpose-app",
			Name:      "Multipurpose App",
			SrcDir:    "multipurpose-app",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("multipurpose-app", "build", "bin", "multipurpose-app.exe"),
				filepath.Join("multipurpose-app", "multipurpose-app.exe"),
			},
			OutExe: filepath.Join("multipurpose-app", "build", "bin", "multipurpose-app.exe"),
		},
		{
			ID:        "smart-trade-manager",
			Name:      "Smart Trade Manager",
			SrcDir:    "smart-trade-manager",
			BuildType: "wails",
			CleanPaths: []string{
				filepath.Join("smart-trade-manager", "build", "bin", "smart-trade-manager.exe"),
				filepath.Join("smart-trade-manager", "smart-trade-manager.exe"),
			},
			OutExe: filepath.Join("smart-trade-manager", "build", "bin", "smart-trade-manager.exe"),
		},
	}
}

// 笏笏 App types 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

type LaunchAppItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Exists  bool   `json:"exists"`
	Running bool   `json:"running"`
}

type GEarthStatus struct {
	Exists  bool `json:"exists"`
	Running bool `json:"running"`
}

type App struct {
	ctx       context.Context
	mu        sync.Mutex
	apps      []LaunchAppItem
	processes map[string]*os.Process
	building  bool
	// When true, App Launcher will stop/kill tracked and known apps on shutdown.
	// Default is false to avoid unexpectedly terminating other apps when closing the
	// launcher window.
	stopChildrenOnExit bool
}

func NewApp() *App {
	return &App{processes: map[string]*os.Process{}, stopChildrenOnExit: false}
}

type dbConfig struct {
	DatabaseURL string `json:"databaseUrl"`
}

func readDatabaseURL(root string) (string, error) {
	candidates := []string{
		filepath.Join(root, "db.local.json"),
		filepath.Join(root, "app-launcher", "db.local.json"),
	}

	for _, candidate := range candidates {
		if !fileExists(candidate) {
			continue
		}

		data, err := os.ReadFile(candidate)
		if err != nil {
			return "", err
		}

		var cfg dbConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			return "", err
		}
		if strings.TrimSpace(cfg.DatabaseURL) != "" {
			return cfg.DatabaseURL, nil
		}
	}

	return "", fmt.Errorf("database config not found in %s", root)
}

func (a *App) CreateMissingTables() string {
	root := a.resolveWorkspaceRoot()
	connString, err := readDatabaseURL(root)

	// If config is missing OR still has an old postgres URL, switch to local SQLite
	isPostgres := strings.HasPrefix(connString, "postgresql://") || strings.HasPrefix(connString, "postgres://")
	if err != nil || isPostgres {
		dbPath := filepath.Join(root, "database.sqlite")
		cfgPath := filepath.Join(root, "db.local.json")
		cfgData := fmt.Sprintf(`{"databaseUrl":"file:%s"}`, filepath.ToSlash(dbPath))
		if werr := os.WriteFile(cfgPath, []byte(cfgData), 0644); werr != nil {
			msg := fmt.Sprintf("CreateMissingTables failed: could not create db.local.json: %v", werr)
			a.emitLog(msg, "error")
			return msg
		}
		connString = "file:" + filepath.ToSlash(dbPath)
		a.emitLog(fmt.Sprintf("Configured local SQLite database at %s", dbPath), "info")
	}

	a.emitLog(fmt.Sprintf("Creating database schema using %s", root), "info")
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	dbPath := strings.TrimPrefix(connString, "file:")
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(root, dbPath)
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		msg := fmt.Sprintf("CreateMissingTables failed: could not create database directory: %v", err)
		a.emitLog(msg, "error")
		return msg
	}
	// Ensure the sqlite file exists before opening
	if !fileExists(dbPath) {
		if err := os.WriteFile(dbPath, []byte{}, 0644); err != nil {
			msg := fmt.Sprintf("CreateMissingTables failed: could not create db file: %v", err)
			a.emitLog(msg, "error")
			return msg
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		msg := fmt.Sprintf("CreateMissingTables failed: connect: %v", err)
		a.emitLog(msg, "error")
		return msg
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		msg := fmt.Sprintf("CreateMissingTables failed: ping: %v", err)
		a.emitLog(msg, "error")
		return msg
	}

	if err := ensureWorkspaceSchema(ctx, db); err != nil {
		msg := fmt.Sprintf("CreateMissingTables failed: schema bootstrap: %v", err)
		a.emitLog(msg, "error")
		return msg
	}
	a.emitLog("Verified shared schemas for all database-backed workspace apps", "success")

	return "Database tables checked/created successfully for all workspace apps"
}

// ResetDatabase wipes the existing database.sqlite and creates a fresh one
// with all tables across every app. Overwrites db.local.json as well.
func (a *App) ResetDatabase() string {
	root := a.resolveWorkspaceRoot()
	dbPath := filepath.Join(root, "database.sqlite")
	cfgPath := filepath.Join(root, "db.local.json")

	// Close database-owning child processes first so they cannot keep the old
	// file open or race the fresh shared-schema bootstrap.
	a.KillAllTasks()

	// Remove old database file if it exists
	if fileExists(dbPath) {
		if err := os.Remove(dbPath); err != nil {
			msg := fmt.Sprintf("ResetDatabase: could not delete old database: %v", err)
			a.emitLog(msg, "error")
			return msg
		}
		a.emitLog("Old database.sqlite removed", "info")
	}

	// Write fresh db.local.json
	cfgData := fmt.Sprintf(`{"databaseUrl":"file:%s"}`, filepath.ToSlash(dbPath))
	if err := os.WriteFile(cfgPath, []byte(cfgData), 0644); err != nil {
		msg := fmt.Sprintf("ResetDatabase: could not write db.local.json: %v", err)
		a.emitLog(msg, "error")
		return msg
	}
	a.emitLog(fmt.Sprintf("db.local.json written → %s", dbPath), "info")

	// CreateMissingTables will create the file and all schemas
	return a.CreateMissingTables()
}

func (a *App) ConfigureLocalDatabase() string {
	root := a.resolveWorkspaceRoot()
	dbPath := filepath.Join(root, "database.sqlite")
	
	// Create db.local.json pointing to it
	cfgPath := filepath.Join(root, "db.local.json")
	cfgData := fmt.Sprintf(`{"databaseUrl":"file:%s"}`, filepath.ToSlash(dbPath))
	if err := os.WriteFile(cfgPath, []byte(cfgData), 0644); err != nil {
		return fmt.Sprintf("Failed to write config: %v", err)
	}
	
	// Ensure file exists
	if !fileExists(dbPath) {
		if err := os.WriteFile(dbPath, []byte(""), 0644); err != nil {
			return fmt.Sprintf("Failed to create db file: %v", err)
		}
	}
	
	// Run schema migrations
	return a.CreateMissingTables()
}

// SetStopChildrenOnExit controls whether App Launcher will stop tracked/known
// child processes when the launcher shuts down. Exposed for UI control.
func (a *App) SetStopChildrenOnExit(v bool) {
	a.mu.Lock()
	a.stopChildrenOnExit = v
	a.mu.Unlock()
}

func (a *App) GetStopChildrenOnExit() bool {
	a.mu.Lock()
	v := a.stopChildrenOnExit
	a.mu.Unlock()
	return v
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.RefreshApps()
}

// 笏笏 Workspace root detection 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

func (a *App) resolveWorkspaceRoot() string {
	// Explicit override wins (e.g. HABBODEALER_ROOT=d:\Habbo-Sandbox\habbodealer).
	if env := strings.TrimSpace(os.Getenv("HABBODEALER_ROOT")); env != "" {
		if abs, err := filepath.Abs(env); err == nil && dirExists(abs) {
			return abs
		}
	}

	cwd, _ := os.Getwd()
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)

	// Seed candidates and walk a few ancestors up from each, so a launcher exe
	// parked in <app>\build\bin still reaches the true workspace root. Without
	// this, heuristic hits on nested app folders (they contain app.go+main.go!)
	// yield a bogus root and builds die with "The directory name is invalid".
	ordered := []string{}
	seen := map[string]struct{}{}
	addCandidate := func(c string) {
		cur := c
		for i := 0; i < 6 && cur != ""; i++ {
			abs, err := filepath.Abs(cur)
			if err != nil {
				break
			}
			if _, dup := seen[abs]; !dup {
				seen[abs] = struct{}{}
				ordered = append(ordered, abs)
			}
			parent := filepath.Dir(abs)
			if parent == abs {
				break
			}
			cur = parent
		}
	}
	addCandidate(cwd)
	addCandidate(exeDir)

	// Pass 1 (strong signal): a folder holding several known app subdirectories.
	for _, abs := range ordered {
		if countKnownSubdirs(abs) >= 3 {
			return abs
		}
	}
	// Pass 2 (legacy heuristic): workspace root has app.go and main.go side by side.
	for _, abs := range ordered {
		if fileExists(filepath.Join(abs, "app.go")) && fileExists(filepath.Join(abs, "main.go")) {
			return abs
		}
	}
	// Pass 3: deterministic absolute fallback (never return a relative dir for exec).
	if cwd != "" {
		if abs, err := filepath.Abs(cwd); err == nil {
			return abs
		}
	}
	if abs, err := filepath.Abs("."); err == nil {
		return abs
	}
	return "."
}

// countKnownSubdirs scores how many declared build-target sources exist as
// subdirectories of abs — a reliable fingerprint of the workspace root.
func countKnownSubdirs(abs string) int {
	n := 0
	for _, t := range knownBuildTargets() {
		if st, err := os.Stat(filepath.Join(abs, t.SrcDir)); err == nil && st.IsDir() {
			n++
		}
	}
	return n
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func canonicalNameFromPath(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	base = strings.ReplaceAll(base, "-", " ")
	base = strings.ReplaceAll(base, "_", " ")
	base = strings.TrimSpace(base)
	if base == "" {
		return "Unknown App"
	}
	words := strings.Fields(base)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// 笏笏 App discovery 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

func (a *App) discoverApps() []LaunchAppItem {
	root := a.resolveWorkspaceRoot()
	targets := knownBuildTargets()

	items := make([]LaunchAppItem, 0)
	seenPath := map[string]struct{}{}

	for _, t := range targets {
		candidates := []string{}
		if t.OutExe != "" {
			candidates = append(candidates, filepath.Join(root, t.OutExe))
		}
		for _, cp := range t.CleanPaths {
			candidates = append(candidates, filepath.Join(root, cp))
		}
		foundPath := ""
		for _, c := range candidates {
			if fileExists(c) {
				foundPath = c
				break
			}
		}
		item := LaunchAppItem{ID: t.ID, Name: t.Name, Path: foundPath, Exists: foundPath != ""}
		if foundPath != "" {
			seenPath[strings.ToLower(foundPath)] = struct{}{}
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Exists != items[j].Exists {
			return items[i].Exists
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	a.mu.Lock()
	for i := range items {
		if a.hasRunningInstanceLocked(items[i].ID) {
			items[i].Running = true
		}
	}
	a.mu.Unlock()

	return items
}

func (a *App) RefreshApps() []LaunchAppItem {
	apps := a.discoverApps()
	a.mu.Lock()
	a.apps = apps
	a.mu.Unlock()
	return apps
}

func (a *App) GetApps() []LaunchAppItem {
	a.mu.Lock()
	if len(a.apps) > 0 {
		apps := make([]LaunchAppItem, len(a.apps))
		copy(apps, a.apps)
		a.mu.Unlock()
		return apps
	}
	a.mu.Unlock()
	return a.RefreshApps()
}

func (a *App) findAppByID(id string) (LaunchAppItem, error) {
	apps := a.GetApps()
	for _, it := range apps {
		if it.ID == id {
			return it, nil
		}
	}
	return LaunchAppItem{}, errors.New("app not found")
}

func (a *App) gEarthExePath() string {
	root := a.resolveWorkspaceRoot()
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)

	candidates := []string{
		filepath.Join(root, "G-Earth.windows-x64", "G-Earth.exe"),
		filepath.Join(root, "app-launcher", "G-Earth.windows-x64", "G-Earth.exe"),
		filepath.Join(exeDir, "G-Earth.windows-x64", "G-Earth.exe"),
	}

	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}

	// Default expected location when it is not present yet.
	return candidates[0]
}

func (a *App) GetGEarthStatus() GEarthStatus {
	exePath := a.gEarthExePath()
	return GEarthStatus{Exists: fileExists(exePath), Running: false}
}

// 笏笏 Launch 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

func buildInstanceKey(appID, port string) string {
	if strings.TrimSpace(port) == "" {
		return appID + "|default"
	}
	return appID + "|" + strings.TrimSpace(port)
}

func (a *App) hasRunningInstanceLocked(appID string) bool {
	prefix := appID + "|"
	for key, proc := range a.processes {
		if proc != nil && strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func normalizePort(raw string) (string, error) {
	port := strings.TrimSpace(raw)
	if port == "" {
		return "", nil
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return "", errors.New("port must be a number between 1 and 65535")
	}
	return strconv.Itoa(n), nil
}

func (a *App) LaunchApp(appID string, port string) string {
	item, err := a.findAppByID(strings.TrimSpace(appID))
	if err != nil {
		return err.Error()
	}
	if !item.Exists || strings.TrimSpace(item.Path) == "" {
		return "executable not found 窶・build it first"
	}

	normalizedPort, err := normalizePort(port)
	if err != nil {
		return err.Error()
	}

	args := []string{}
	if normalizedPort != "" {
		args = []string{"-p", normalizedPort}
	}

	// Always allow launching a new instance when user clicks Run.
	// Use a unique key so stale/default entries never block future launches.
	instanceKey := fmt.Sprintf("%s|%s|%d", item.ID, normalizedPort, time.Now().UnixNano())

	cmd := exec.Command(item.Path, args...)
	cmd.Dir = filepath.Dir(item.Path)
	if databaseURL, err := readDatabaseURL(a.resolveWorkspaceRoot()); err == nil && strings.TrimSpace(databaseURL) != "" {
		dbPath := strings.TrimPrefix(strings.TrimSpace(databaseURL), "file:")
		if !filepath.IsAbs(dbPath) {
			dbPath = filepath.Join(a.resolveWorkspaceRoot(), dbPath)
		}
		sharedURL := "file:" + filepath.ToSlash(dbPath)
		cmd.Env = append(os.Environ(), "ROLL_ORIGINS_DB_URL="+sharedURL)
	}
	hideWindow(cmd)

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		return fmt.Sprintf("failed to launch: %v", err)
	}

	a.mu.Lock()
	a.processes[instanceKey] = cmd.Process
	a.mu.Unlock()

	// Consume stdout and stderr but do not stream them to the build log.
	go func() {
		defer stdout.Close()
		_, _ = io.Copy(io.Discard, stdout)
	}()
	go func() {
		defer stderr.Close()
		_, _ = io.Copy(io.Discard, stderr)
	}()

	go func(key string, c *exec.Cmd, name string) {
		_ = c.Wait()
		a.mu.Lock()
		delete(a.processes, key)
		a.mu.Unlock()
		// No longer emitting "Process exited" to build log to keep it clean.
	}(instanceKey, cmd, item.Name)

	a.RefreshApps()
	return "ok"
}

func (a *App) LaunchGEarth() string {
	exePath := a.gEarthExePath()
	if !fileExists(exePath) {
		return "G-Earth.exe not found at G-Earth.windows-x64/G-Earth.exe"
	}

	if runtime.GOOS == "windows" {
		exeEscaped := strings.ReplaceAll(exePath, "'", "''")
		dirEscaped := strings.ReplaceAll(filepath.Dir(exePath), "'", "''")
		psCmd := fmt.Sprintf("Start-Process -FilePath '%s' -WorkingDirectory '%s' -Verb RunAs", exeEscaped, dirEscaped)
		cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
		hideWindow(cmd)
		if err := cmd.Run(); err != nil {
			return fmt.Sprintf("failed to launch G-Earth as admin: %v", err)
		}
		return "ok"
	}

	cmd := exec.Command(exePath)
	cmd.Dir = filepath.Dir(exePath)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Sprintf("failed to launch G-Earth: %v", err)
	}

	go func(c *exec.Cmd) {
		_ = c.Wait()
	}(cmd)

	return "ok"
}

// 笏笏 Build helpers 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

func (a *App) emitLog(line, kind string) {
	if a.ctx == nil {
		return
	}
	wailsrt.EventsEmit(a.ctx, "buildLog", map[string]string{
		"line": line,
		"kind": kind,
	})
}

// findTool looks up a CLI tool in PATH then common Windows install locations.
func findTool(name string) string {
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	if runtime.GOOS == "windows" {
		extras := []string{
			filepath.Join(os.Getenv("GOPATH"), "bin", name+".exe"),
			filepath.Join(os.Getenv("USERPROFILE"), "go", "bin", name+".exe"),
		}
		for _, e := range extras {
			if fileExists(e) {
				return e
			}
		}
	}
	return name
}

func (a *App) streamToLog(r io.ReadCloser, prefix, defaultKind string) {
	defer r.Close()
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		kind := defaultKind
		low := strings.ToLower(line)
		if strings.Contains(low, "error") || strings.Contains(low, "failed") || strings.Contains(low, "cannot") {
			kind = "error"
		}
		a.emitLog(prefix+line, kind)
	}
}

func (a *App) runCmd(dir string, args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	if !filepath.IsAbs(dir) {
		if ad, err := filepath.Abs(dir); err == nil {
			dir = ad
		}
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("working directory does not exist: %q (bad workspace-root resolution?)", dir)
	}
	cmd.Dir = dir
	hideWindow(cmd)

	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()

	if err := cmd.Start(); err != nil {
		return err
	}

	go a.streamToLog(stdout, "    ", "info")
	go a.streamToLog(stderr, "    ", "error")

	return cmd.Wait()
}

func (a *App) killTrackedProcessesForApp(appID string) int {
	a.mu.Lock()
	keys := make([]string, 0)
	procs := make([]*os.Process, 0)
	for key, proc := range a.processes {
		if proc != nil && strings.HasPrefix(key, appID+"|") {
			keys = append(keys, key)
			procs = append(procs, proc)
		}
	}
	a.mu.Unlock()

	killed := 0
	for i, p := range procs {
		if p == nil {
			continue
		}
		if err := p.Kill(); err == nil {
			killed++
		} else {
			a.emitLog(fmt.Sprintf("  warn: could not kill tracked process %s: %v", keys[i], err), "error")
		}
	}

	a.mu.Lock()
	for _, key := range keys {
		delete(a.processes, key)
	}
	a.mu.Unlock()

	return killed
}

func (a *App) stopProcessByExePath(exePath string) {
	if runtime.GOOS != "windows" || strings.TrimSpace(exePath) == "" {
		return
	}

	escaped := strings.ReplaceAll(exePath, "'", "''")
	ps := fmt.Sprintf("Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq '%s' } | ForEach-Object { Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue }", escaped)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	hideWindow(cmd)
	_ = cmd.Run()
}

func (a *App) stopProcessByExeName(exePath string) {
	if runtime.GOOS != "windows" || strings.TrimSpace(exePath) == "" {
		return
	}

	name := filepath.Base(exePath)
	if strings.TrimSpace(name) == "" {
		return
	}
	cmd := exec.Command("taskkill", "/F", "/IM", name)
	hideWindow(cmd)
	_ = cmd.Run()
}

func (a *App) closeBuildTargetProcesses(t buildTarget, root string) {
	killedTracked := a.killTrackedProcessesForApp(t.ID)
	if killedTracked > 0 {
		a.emitLog(fmt.Sprintf("  stopped %d tracked instance(s) for %s", killedTracked, t.Name), "info")
	}

	seen := map[string]struct{}{}
	paths := make([]string, 0)
	if t.OutExe != "" {
		full := filepath.Join(root, t.OutExe)
		paths = append(paths, full)
		seen[strings.ToLower(full)] = struct{}{}
	}
	for _, rel := range t.CleanPaths {
		full := filepath.Join(root, rel)
		low := strings.ToLower(full)
		if _, ok := seen[low]; ok {
			continue
		}
		seen[low] = struct{}{}
		paths = append(paths, full)
	}

	for _, p := range paths {
		a.stopProcessByExePath(p)
		a.stopProcessByExeName(p)
	}
}

func (a *App) removeWithRetries(full string) error {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		if err := os.Remove(full); err == nil {
			return nil
		} else {
			lastErr = err
		}

		// Try to release any file lock from still-running instances.
		a.stopProcessByExePath(full)
		a.stopProcessByExeName(full)
		time.Sleep(150 * time.Millisecond)
	}
	return lastErr
}

func (a *App) buildOne(t buildTarget, root string) error {
	a.closeBuildTargetProcesses(t, root)

	// Delete old exes before building
	for _, rel := range t.CleanPaths {
		full := filepath.Join(root, rel)
		if fileExists(full) {
			a.emitLog(fmt.Sprintf("  rm  %s", rel), "info")
			if err := a.removeWithRetries(full); err != nil {
				a.emitLog(fmt.Sprintf("  warn: could not remove %s: %v", rel, err), "error")
				a.emitLog("  hint: run App Launcher as Administrator if process permissions block cleanup", "error")
			}
		}
	}

	srcDir := filepath.Join(root, t.SrcDir)
	switch t.BuildType {
	case "wails":
		exe := findTool("wails")
		a.emitLog(fmt.Sprintf("  wails build  [dir: %s]", t.SrcDir), "info")
		return a.runCmd(srcDir, exe, "build")
	case "go":
		exe := findTool("go")
		a.emitLog(fmt.Sprintf("  go build .   [dir: %s]", t.SrcDir), "info")
		return a.runCmd(srcDir, exe, "build", ".")
	default:
		return fmt.Errorf("unknown build type %q", t.BuildType)
	}
}

// BuildAll removes old exes and rebuilds every known app.
// Progress is streamed as "buildLog" events; returns "building" immediately.
func (a *App) BuildAll() string {
	a.mu.Lock()
	if a.building {
		a.mu.Unlock()
		return "build already in progress"
	}
	a.building = true
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			a.building = false
			a.mu.Unlock()
			a.RefreshApps()
			a.emitLog("*** All builds complete ***", "success")
		}()

		root := a.resolveWorkspaceRoot()
		targets := knownBuildTargets()

		a.emitLog(fmt.Sprintf("Root: %s", root), "info")
		a.emitLog(fmt.Sprintf("Building %d app(s)...", len(targets)), "info")

		for _, t := range targets {
			a.emitLog(fmt.Sprintf("笆ｶ [%s]", t.Name), "info")
			start := time.Now()
			if err := a.buildOne(t, root); err != nil {
				a.emitLog(fmt.Sprintf("笨・[%s] FAILED: %v", t.Name, err), "error")
			} else {
				a.emitLog(fmt.Sprintf("笨・[%s] done (%.1fs)", t.Name, time.Since(start).Seconds()), "success")
			}
		}
	}()

	return "building"
}

// BuildSingle removes old exe and rebuilds one app by ID.
func (a *App) BuildSingle(appID string) string {
	root := a.resolveWorkspaceRoot()
	targets := knownBuildTargets()

	var found *buildTarget
	for i := range targets {
		if targets[i].ID == appID {
			found = &targets[i]
			break
		}
	}
	if found == nil {
		return fmt.Sprintf("no build target for %q", appID)
	}

	a.mu.Lock()
	if a.building {
		a.mu.Unlock()
		return "build already in progress"
	}
	a.building = true
	a.mu.Unlock()

	go func(t buildTarget) {
		defer func() {
			a.mu.Lock()
			a.building = false
			a.mu.Unlock()
			a.RefreshApps()
			a.emitLog("*** Build complete ***", "success")
		}()

		a.emitLog(fmt.Sprintf("笆ｶ [%s]", t.Name), "info")
		start := time.Now()
		if err := a.buildOne(t, root); err != nil {
			a.emitLog(fmt.Sprintf("笨・[%s] FAILED: %v", t.Name, err), "error")
		} else {
			a.emitLog(fmt.Sprintf("笨・[%s] done (%.1fs)", t.Name, time.Since(start).Seconds()), "success")
		}
	}(*found)

	return "building"
}

// GetBuildTargets returns known build target IDs/names for the UI.
func (a *App) GetBuildTargets() []map[string]string {
	targets := knownBuildTargets()
	out := make([]map[string]string, 0, len(targets))
	for _, t := range targets {
		out = append(out, map[string]string{"id": t.ID, "name": t.Name})
	}
	return out
}

// IsBuilding reports whether a build is currently running.
func (a *App) IsBuilding() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.building
}

// KillApp forcibly stops all tracked instances for a specific app ID.
func (a *App) KillApp(appID string) string {
	a.emitLog(fmt.Sprintf("KillApp invoked for %s", appID), "info")

	root := a.resolveWorkspaceRoot()
	targets := knownBuildTargets()

	var target *buildTarget
	for i := range targets {
		if targets[i].ID == appID {
			target = &targets[i]
			break
		}
	}

	if target == nil {
		// Even if not a known target, try to kill any tracked processes with this prefix
		killed := a.killTrackedProcessesForApp(appID)
		a.RefreshApps()
		return fmt.Sprintf("killed %d untracked instance(s) for %s", killed, appID)
	}

	a.closeBuildTargetProcesses(*target, root)
	a.RefreshApps()
	return "ok"
}

// 笏笏 Main 笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏笏

func (a *App) shutdown(ctx context.Context) {
	a.emitLog("Shutdown requested", "info")

	// Respect user preference: only stop children if explicitly enabled.
	a.mu.Lock()
	stopChildren := a.stopChildrenOnExit
	a.mu.Unlock()

	if !stopChildren {
		a.emitLog("Shutdown: not terminating other apps (stopChildrenOnExit=false)", "info")
		return
	}

	a.emitLog("Shutdown: stopping processes", "info")

	root := a.resolveWorkspaceRoot()
	targets := knownBuildTargets()
	for _, t := range targets {
		a.closeBuildTargetProcesses(t, root)
	}

	// Stop G-Earth explicitly
	gPath := a.gEarthExePath()
	a.stopProcessByExePath(gPath)
	a.stopProcessByExeName(gPath)

	// Kill any remaining tracked processes
	a.mu.Lock()
	keys := make([]string, 0, len(a.processes))
	procs := make([]*os.Process, 0, len(a.processes))
	for k, p := range a.processes {
		keys = append(keys, k)
		procs = append(procs, p)
	}
	a.mu.Unlock()

	for i, p := range procs {
		if p == nil {
			continue
		}
		if err := p.Kill(); err == nil {
			a.emitLog(fmt.Sprintf("  killed tracked process %s", keys[i]), "info")
		} else {
			a.emitLog(fmt.Sprintf("  warn: could not kill tracked process %s: %v", keys[i], err), "error")
		}
	}

	a.mu.Lock()
	a.processes = map[string]*os.Process{}
	a.mu.Unlock()

	// Final fallback on Windows: taskkill known names
	if runtime.GOOS == "windows" {
		tk1 := exec.Command("taskkill", "/F", "/IM", "G-Earth.exe")
		hideWindow(tk1)
		_ = tk1.Run()
		for _, t := range targets {
			for _, rel := range append([]string{t.OutExe}, t.CleanPaths...) {
				if strings.TrimSpace(rel) == "" {
					continue
				}
				name := filepath.Base(rel)
				if name == "" {
					continue
				}
				tk2 := exec.Command("taskkill", "/F", "/IM", name)
				hideWindow(tk2)
				_ = tk2.Run()
			}
		}
	}

	a.emitLog("Shutdown complete", "info")
}

// KillAllTasks forcibly stops all known/ tracked child processes immediately
// and clears the tracked process list. Returns a status string for UI display.
func (a *App) GetDatabaseConfig() string {
	root := a.resolveWorkspaceRoot()
	connString, err := readDatabaseURL(root)
	if err != nil {
		return `{"error": "` + err.Error() + `"}`
	}
	
	dbPath := strings.TrimPrefix(connString, "file:")
	
	info := map[string]string{
		"path": dbPath,
		"dbeaver_driver": "SQLite",
		"dbeaver_host": "localhost",
		"instructions": "To connect in DBeaver:\n1. Click 'New Database Connection'\n2. Select 'SQLite' as the driver\n3. Set 'Path' to: " + dbPath + "\n4. No username or password is required.\n5. Click Finish.",
	}
	
	b, _ := json.MarshalIndent(info, "", "  ")
	return string(b)
}

func (a *App) QueryTable(tableName string) string {
	allowed := map[string]bool{
		"game_history_entries": true,
		"auto_payouts":         true,
	}
	if !allowed[tableName] {
		return "Error: table not allowed"
	}
	
	root := a.resolveWorkspaceRoot()
	connString, err := readDatabaseURL(root)
	if err != nil {
		return "Error reading DB config: " + err.Error()
	}
	dbPath := strings.TrimPrefix(connString, "file:")
	
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return "Error opening DB: " + err.Error()
	}
	defer db.Close()
	
	rows, err := db.Query("SELECT * FROM " + tableName + " ORDER BY id DESC LIMIT 50")
	if err != nil {
		return "Error querying table: " + err.Error()
	}
	defer rows.Close()
	
	cols, err := rows.Columns()
	if err != nil {
		return "Error getting columns: " + err.Error()
	}
	
	var result []map[string]interface{}
	for rows.Next() {
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		
		if err := rows.Scan(columnPointers...); err != nil {
			return "Error scanning row: " + err.Error()
		}
		
		m := make(map[string]interface{})
		for i, colName := range cols {
			val := columnPointers[i].(*interface{})
			if val != nil && *val != nil {
				if b, ok := (*val).([]byte); ok {
					m[colName] = string(b)
				} else {
					m[colName] = *val
				}
			} else {
				m[colName] = nil
			}
		}
		result = append(result, m)
	}
	
	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "Error marshaling JSON: " + err.Error()
	}
	
	return string(jsonBytes)
}

func (a *App) KillAllTasks() string {
	a.emitLog("KillAllTasks invoked", "info")

	root := a.resolveWorkspaceRoot()
	targets := knownBuildTargets()

	for _, t := range targets {
		a.closeBuildTargetProcesses(t, root)
	}

	// Stop G-Earth explicitly
	gPath := a.gEarthExePath()
	a.stopProcessByExePath(gPath)
	a.stopProcessByExeName(gPath)

	// Kill any remaining tracked processes
	a.mu.Lock()
	keys := make([]string, 0, len(a.processes))
	procs := make([]*os.Process, 0, len(a.processes))
	for k, p := range a.processes {
		keys = append(keys, k)
		procs = append(procs, p)
	}
	a.mu.Unlock()

	killed := 0
	for i, p := range procs {
		if p == nil {
			continue
		}
		if err := p.Kill(); err == nil {
			killed++
			a.emitLog(fmt.Sprintf("  killed tracked process %s", keys[i]), "info")
		} else {
			a.emitLog(fmt.Sprintf("  warn: could not kill tracked process %s: %v", keys[i], err), "error")
		}
	}

	a.mu.Lock()
	a.processes = map[string]*os.Process{}
	a.mu.Unlock()

	// Final fallback on Windows: taskkill known names
	if runtime.GOOS == "windows" {
		tk1 := exec.Command("taskkill", "/F", "/IM", "G-Earth.exe")
		hideWindow(tk1)
		_ = tk1.Run()
		for _, t := range targets {
			for _, rel := range append([]string{t.OutExe}, t.CleanPaths...) {
				if strings.TrimSpace(rel) == "" {
					continue
				}
				name := filepath.Base(rel)
				if name == "" {
					continue
				}
				tk2 := exec.Command("taskkill", "/F", "/IM", name)
				hideWindow(tk2)
				_ = tk2.Run()
			}
		}
	}

	return fmt.Sprintf("killed %d tracked process(es)", killed)
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			f, _ := os.OpenFile("crash.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if f != nil {
				now := time.Now().Format("2006-01-02 15:04:05")
				stack := make([]byte, 4096)
				stack = stack[:runtime.Stack(stack, false)]
				_, _ = f.WriteString(fmt.Sprintf("[%s] PANIC: %v\n%s\n", now, r, stack))
				f.Close()
			}
			time.Sleep(time.Second)
		}
	}()
	app := NewApp()

	err := wails.Run(&options.App{
		Title:             "App Launcher",
		Width:             680,
		Height:            600,
		MinWidth:          560,
		MinHeight:         460,
		DisableResize:     false,
		StartHidden:       false,
		HideWindowOnClose: false,
		OnStartup:         app.startup,
		OnShutdown:        app.shutdown,
		Bind:              []interface{}{app},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 14, G: 18, B: 25, A: 1},
	})

	if err != nil {
		panic(err)
	}
}
