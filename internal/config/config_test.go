package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveUsesProtectedFileAndLoadReadsIt(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "nested", "config.json")
	t.Setenv("ESTAT_CONFIG", configPath)
	t.Setenv(AppIDEnvironment, "")

	path, err := Save(" test-secret ")
	if err != nil {
		t.Fatal(err)
	}
	if path != configPath {
		t.Fatalf("path = %q, want %q", path, configPath)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("permissions = %o, want 600", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var value Config
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	if value.AppID != "test-secret" {
		t.Fatalf("saved app ID = %q", value.AppID)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Config.AppID != "test-secret" || loaded.Source != "file" {
		t.Fatalf("unexpected loaded config: %#v", loaded)
	}
}
