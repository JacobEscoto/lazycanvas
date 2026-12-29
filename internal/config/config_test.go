package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func isolateConfigDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CONFIG_HOME isolation is configured for linux")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	return dir
}

// TestHasConfigAndLoadMissing verifies behavior when no configuration file exists.
func TestHasConfigAndLoadMissing(t *testing.T) {
	isolateConfigDir(t)

	exists, err := HasConfig()
	if err != nil {
		t.Fatalf("HasConfig failed: %v", err)
	}
	if exists {
		t.Fatalf("expected HasConfig to be false on empty directory")
	}
	if _, err := Load(); err == nil {
		t.Fatalf("expected error from Load when config is missing")
	}
}

// TestSaveAndLoadRoundTrip ensures valid configurations persist and reload cleanly.
func TestSaveAndLoadRoundTrip(t *testing.T) {
	isolateConfigDir(t)

	want := Config{
		InstituteURL: "https://educationhn.instructure.com",
		Token:        "secret-test-token",
	}
	if err := want.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	exists, err := HasConfig()
	if err != nil || !exists {
		t.Fatalf("expected HasConfig=true after Save (exists=%v, err=%v)", exists, err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if got.InstituteURL != want.InstituteURL || got.Token != want.Token {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// TestSaveOverwriteAtomic verifies that saving a second time replaces the config
// without leaving stray temporary files behind.
func TestSaveOverwriteAtomic(t *testing.T) {
	isolateConfigDir(t)

	first := Config{InstituteURL: "https://old.example.edu", Token: "tok-1"}
	if err := first.Save(); err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	second := Config{InstituteURL: "https://new.example.edu", Token: "tok-2"}
	if err := second.Save(); err != nil {
		t.Fatalf("second Save failed: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got.InstituteURL != second.InstituteURL || got.Token != second.Token {
		t.Fatalf("got %+v, want %+v", got, second)
	}

	cfgDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir failed: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(cfgDir, "lazycanvas"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".tmp" || len(entry.Name()) > 0 && entry.Name()[0] == '.' {
			t.Fatalf("found leftover temp file %q in config dir", entry.Name())
		}
	}
}
