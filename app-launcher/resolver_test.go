package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Regression guard: resolveWorkspaceRoot must land on the true habbodealer
// workspace root even when the launcher's cwd is an app folder (or its exe
// sits in <app>\build\bin). Previously the app.go+main.go heuristic matched
// app-launcher itself, producing roots like <...>\app-launcher, so
// `wails build` died with:
//
//	fork/exec C:\Users\...\wails.exe: The directory name is invalid.
func TestResolveWorkspaceRoot(t *testing.T) {
	root := (&App{}).resolveWorkspaceRoot()

	if !strings.Contains(strings.ToLower(root), "habbodealer") {
		t.Fatalf("resolved root %q does not look like the habbodealer workspace", root)
	}
	for _, sub := range []string{"smart-trade-manager", "packet-watcher", "app-launcher"} {
		full := filepath.Join(root, sub)
		if st, err := os.Stat(full); err != nil || !st.IsDir() {
			t.Fatalf("expected known app dir %s under resolved root %q", full, root)
		}
	}
}
