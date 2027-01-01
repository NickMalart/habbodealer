package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadDatabaseURLFromConfig(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "db.local.json")
	configContent := []byte(`{"databaseUrl":"postgresql://example/db"}`)
	if err := os.WriteFile(configPath, configContent, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	got, err := readDatabaseURL(tempDir)
	if err != nil {
		t.Fatalf("readDatabaseURL returned error: %v", err)
	}
	if got != "postgresql://example/db" {
		t.Fatalf("readDatabaseURL returned %q, want %q", got, "postgresql://example/db")
	}
}

func TestPacketWatcherBuildTarget(t *testing.T) {
	for _, target := range knownBuildTargets() {
		if target.ID != "packet-watcher" {
			continue
		}
		if target.Name != "Packet Watcher" {
			t.Fatalf("unexpected launcher name: %q", target.Name)
		}
		if target.SrcDir != "packet-watcher" {
			t.Fatalf("unexpected source directory: %q", target.SrcDir)
		}
		wantExe := filepath.Join("packet-watcher", "build", "bin", "packet-watcher.exe")
		if target.OutExe != wantExe {
			t.Fatalf("executable path = %q, want %q", target.OutExe, wantExe)
		}
		return
	}
	t.Fatal("Packet Watcher is missing from the app launcher targets")
}
