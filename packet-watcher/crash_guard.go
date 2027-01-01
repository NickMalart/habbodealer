package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	crashPopupMu   sync.Mutex
	lastCrashPopup time.Time
)

// showWindowsErrorBox displays a native Windows MessageBox so errors are visible
// even in a -H windowsgui build or if WebView2 has crashed.
func showWindowsErrorBox(title, body string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	msgBox := user32.NewProc("MessageBoxW")
	titlePtr, err1 := syscall.UTF16PtrFromString(title)
	bodyPtr, err2 := syscall.UTF16PtrFromString(body)
	if err1 != nil || err2 != nil {
		return
	}
	const (
		mbOK        = 0x00000000
		mbIconError = 0x00000010
		mbTopMost   = 0x00040000
	)
	_, _, _ = msgBox.Call(
		0,
		uintptr(unsafe.Pointer(bodyPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(mbOK|mbIconError|mbTopMost),
	)
}

func writeCrashLog(source string, errVal any, stack []byte) string {
	dir := bobbaDataDir()
	logPath := filepath.Join(dir, "packet_watcher_crash.log")
	entry := fmt.Sprintf(
		"=== %s [%s] ===\nError: %v\n%s\n\n",
		time.Now().Format("2006-01-02 15:04:05"),
		source,
		errVal,
		string(stack),
	)
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		_, _ = f.WriteString(entry)
		_ = f.Close()
	}
	return logPath
}

// recoverAndReport catches any panic in a goroutine or packet handler so the app
// stays alive, logs the full stack trace to packet_watcher_crash.log, and pops up
// a Windows error box (throttled to avoid popup storms).
func recoverAndReport(source string) {
	r := recover()
	if r == nil {
		return
	}
	stack := debug.Stack()
	logPath := writeCrashLog(source, r, stack)

	crashPopupMu.Lock()
	shouldPopup := time.Since(lastCrashPopup) > 10*time.Second
	if shouldPopup {
		lastCrashPopup = time.Now()
	}
	crashPopupMu.Unlock()

	if shouldPopup {
		snippet := string(stack)
		if len(snippet) > 900 {
			snippet = snippet[:900] + "\n..."
		}
		body := fmt.Sprintf(
			"Packet Watcher caught an error in %s and recovered.\n\nError: %v\n\nFull crash log saved to:\n%s\n\nStack:\n%s",
			source, r, logPath, snippet,
		)
		go showWindowsErrorBox("Packet Watcher Error ("+source+")", body)
	}
}

// ReportFrontendError logs a frontend JS crash/unhandled rejection to packet_watcher_crash.log
// and shows a native Windows error box so the cause is immediately visible.
func (a *App) ReportFrontendError(source string, detail string) {
	if source == "" {
		source = "frontend"
	}
	logPath := writeCrashLog("frontend/"+source, detail, nil)

	crashPopupMu.Lock()
	shouldPopup := time.Since(lastCrashPopup) > 10*time.Second
	if shouldPopup {
		lastCrashPopup = time.Now()
	}
	crashPopupMu.Unlock()

	if shouldPopup {
		msg := detail
		if len(msg) > 900 {
			msg = msg[:900] + "\n..."
		}
		body := fmt.Sprintf(
			"Packet Watcher UI hit an error (%s).\n\n%s\n\nFull log saved to:\n%s",
			source, msg, logPath,
		)
		go showWindowsErrorBox("Packet Watcher UI Error", body)
	}
}
