package cache

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// samplePayload represents a minimal cached value used across unit tests.
type samplePayload struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// newTestStore creates a Store backed by an isolated temporary directory.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	return &Store{dir: t.TempDir()}
}

// writeRawEntry writes an Entry directly to key so tests can control FetchedAt
// without waiting for real TTL timers to expire.
func writeRawEntry[T any](t *testing.T, s *Store, key string, entry Entry[T]) {
	t.Helper()
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal raw entry: %v", err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, key+".json"), raw, 0o600); err != nil {
		t.Fatalf("write raw entry: %v", err)
	}
}

// TestSetAndGet verifies that Set persists data atomically and Get returns it as fresh.
func TestSetAndGet(t *testing.T) {
	store := newTestStore(t)
	want := samplePayload{ID: 42, Name: "Calculus I"}

	if err := Set(store, "course_42", want); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, fresh, err := Get[samplePayload](store, "course_42", time.Hour)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !fresh {
		t.Fatalf("expected fresh entry, got stale")
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// TestGetMissCorruptedAndInvalidKeys checks missing entries, malformed JSON,
// and rejection of unsafe cache keys.
func TestGetMissCorruptedAndInvalidKeys(t *testing.T) {
	store := newTestStore(t)

	if _, _, err := Get[string](store, "missing", time.Minute); !errors.Is(err, ErrMiss) {
		t.Fatalf("expected ErrMiss for missing key, got %v", err)
	}

	corruptPath := filepath.Join(store.dir, "corrupt.json")
	if err := os.WriteFile(corruptPath, []byte("{invalid-json"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, _, err := Get[string](store, "corrupt", time.Minute); !errors.Is(err, ErrMiss) {
		t.Fatalf("expected ErrMiss for corrupted entry, got %v", err)
	}

	for _, badKey := range []string{"", "../secret", "dir/file", `dir\file`} {
		if _, _, err := Get[string](store, badKey, time.Minute); err == nil || errors.Is(err, ErrMiss) {
			t.Fatalf("expected validation error for key %q, got %v", badKey, err)
		}
	}
}

// TestGetExpired confirms that expired entries return their stored payload with fresh set to false.
func TestGetExpired(t *testing.T) {
	store := newTestStore(t)
	writeRawEntry(t, store, "expired", Entry[string]{
		FetchedAt: time.Now().UTC().Add(-2 * time.Hour),
		Data:      "old-value",
	})

	got, fresh, err := Get[string](store, "expired", time.Hour)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if fresh {
		t.Fatalf("expected stale entry, got fresh")
	}
	if got != "old-value" {
		t.Fatalf("got %q, want %q", got, "old-value")
	}
}

// TestFetchFreshSkipsLoader verifies that Fetch serves a fresh cached value without invoking fn.
func TestFetchFreshSkipsLoader(t *testing.T) {
	store := newTestStore(t)
	if err := Set(store, "courses", []string{"MAT103"}); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	called := false
	got, err := Fetch(store, "courses", time.Hour, false, func() ([]string, error) {
		called = true
		return []string{"NEW"}, nil
	})
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}
	if called {
		t.Fatalf("expected loader not to be called for fresh cache entry")
	}
	if len(got) != 1 || got[0] != "MAT103" {
		t.Fatalf("got %v, want [MAT103]", got)
	}
}

// TestFetchStaleFallbackAndForceRefresh checks stale fallback when forceRefresh is false
// and strict error propagation without overwriting the cached file when forceRefresh is true.
func TestFetchStaleFallbackAndForceRefresh(t *testing.T) {
	store := newTestStore(t)
	writeRawEntry(t, store, "inbox", Entry[string]{
		FetchedAt: time.Now().UTC().Add(-2 * time.Hour),
		Data:      "stale-data",
	})

	networkErr := errors.New("network unavailable")

	got, err := Fetch(store, "inbox", time.Minute, false, func() (string, error) {
		return "", networkErr
	})
	if err != nil {
		t.Fatalf("expected stale fallback with nil error, got %v", err)
	}
	if got != "stale-data" {
		t.Fatalf("got %q, want %q", got, "stale-data")
	}

	if _, err := Fetch(store, "inbox", time.Minute, true, func() (string, error) {
		return "", networkErr
	}); !errors.Is(err, networkErr) {
		t.Fatalf("expected networkErr on forced refresh failure, got %v", err)
	}

	stillCached, _, err := Get[string](store, "inbox", time.Hour)
	if err != nil || stillCached != "stale-data" {
		t.Fatalf("expected cached entry to remain intact, got %q (err=%v)", stillCached, err)
	}
}

// TestNilStore verifies that all cache operations handle a nil Store gracefully.
func TestNilStore(t *testing.T) {
	var store *Store

	if _, fresh, err := Get[string](store, "any", time.Minute); fresh || !errors.Is(err, ErrMiss) {
		t.Fatalf("expected ErrMiss on nil store, got fresh=%v err=%v", fresh, err)
	}
	if err := Set(store, "any", "value"); err != nil {
		t.Fatalf("expected nil error on Set with nil store, got %v", err)
	}
	got, err := Fetch(store, "any", time.Minute, false, func() (string, error) {
		return "live", nil
	})
	if err != nil || got != "live" {
		t.Fatalf("expected Fetch to bypass nil store, got %q (err=%v)", got, err)
	}
	if err := store.Delete("any"); err != nil {
		t.Fatalf("expected nil error on Delete with nil store, got %v", err)
	}
	if err := store.Clear(); err != nil {
		t.Fatalf("expected nil error on Clear with nil store, got %v", err)
	}
}

// TestDeleteAndClear verifies single-entry removal (including missing keys) and full cache cleanup.
func TestDeleteAndClear(t *testing.T) {
	store := newTestStore(t)
	if err := Set(store, "a", 1); err != nil {
		t.Fatalf("Set a failed: %v", err)
	}
	if err := Set(store, "b", 2); err != nil {
		t.Fatalf("Set b failed: %v", err)
	}

	if err := store.Delete("a"); err != nil {
		t.Fatalf("Delete a failed: %v", err)
	}
	if err := store.Delete("does-not-exist"); err != nil {
		t.Fatalf("Delete missing key failed: %v", err)
	}
	if _, _, err := Get[int](store, "a", time.Hour); !errors.Is(err, ErrMiss) {
		t.Fatalf("expected ErrMiss after Delete, got %v", err)
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if _, err := os.Stat(store.dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected cache dir to be removed, stat err=%v", err)
	}
}

// TestNewNamespacesByBaseURL ensures URL normalization yields the same directory
// while distinct instances are isolated under separate subdirectories.
func TestNewNamespacesByBaseURL(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CACHE_HOME redirection is tested on Linux")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	s1, err := New("https://Canvas.Example.edu/")
	if err != nil {
		t.Fatalf("New s1 failed: %v", err)
	}
	s2, err := New("https://canvas.example.edu")
	if err != nil {
		t.Fatalf("New s2 failed: %v", err)
	}
	s3, err := New("https://other.example.edu")
	if err != nil {
		t.Fatalf("New s3 failed: %v", err)
	}

	if s1.dir != s2.dir {
		t.Fatalf("expected normalized URLs to share directory: %q vs %q", s1.dir, s2.dir)
	}
	if s1.dir == s3.dir {
		t.Fatalf("expected distinct URLs to use separate directories: %q", s1.dir)
	}
}

// TestConcurrentAccess exercises concurrent Get and Set calls to catch lock bugs
// and data races when executed with go test -race.
func TestConcurrentAccess(t *testing.T) {
	store := newTestStore(t)
	if err := Set(store, "shared", samplePayload{ID: 0, Name: "init"}); err != nil {
		t.Fatalf("initial Set failed: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				if err := Set(store, "shared", samplePayload{ID: n*100 + j, Name: "v"}); err != nil {
					t.Errorf("concurrent Set failed: %v", err)
				}
			}
		}(i)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				if _, _, err := Get[samplePayload](store, "shared", time.Hour); err != nil && !errors.Is(err, ErrMiss) {
					t.Errorf("concurrent Get failed: %v", err)
				}
			}
		}()
	}
	wg.Wait()
}
