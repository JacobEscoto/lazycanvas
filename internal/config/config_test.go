package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func isolateConfigDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CONFIG_HOME isolation is configured for linux")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv(EnvTokenKey, "")
	keyring.MockInit()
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

// TestSaveAndLoadRoundTrip ensures valid configurations persist and reload cleanly via keyring.
func TestSaveAndLoadRoundTrip(t *testing.T) {
	isolateConfigDir(t)

	want := Config{
		InstituteURL:   "https://educationhn.instructure.com",
		Token:          "secret-test-token",
		MinimizeToTray: false,
	}
	if err := want.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Token must not be stored in plaintext inside config.json when keyring is available.
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir failed: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(cfgDir, AppDir, ConfigFile))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if strings.Contains(string(raw), want.Token) {
		t.Fatalf("expected token to be omitted from config.json, got %s", string(raw))
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if got.InstituteURL != want.InstituteURL ||
		got.Token != want.Token ||
		got.MinimizeToTray != want.MinimizeToTray ||
		got.TokenStorage != "keyring" {
		t.Fatalf("got %+v, want %+v (storage=keyring)", got, want)
	}
}

// TestSaveFallbackWhenKeyringUnavailable verifies config.json fallback when keyring fails.
func TestSaveFallbackWhenKeyringUnavailable(t *testing.T) {
	isolateConfigDir(t)
	keyring.MockInitWithError(errors.New("secret service unavailable"))

	want := Config{
		InstituteURL: "https://educationhn.instructure.com",
		Token:        "fallback-token",
	}
	if err := want.Save(); err != nil {
		t.Fatalf("Save fallback failed: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load fallback failed: %v", err)
	}
	if got.Token != want.Token || got.TokenStorage != "file" {
		t.Fatalf("got token=%q storage=%q, want token=%q storage=file", got.Token, got.TokenStorage, want.Token)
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
