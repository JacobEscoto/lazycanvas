// Package cache provides a file-based JSON cache with TTL expiration,
// stale-data fallback, and atomic writes for Canvas LMS responses.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ErrMiss is returned when a cache entry does not exist or cannot be decoded.
var ErrMiss = errors.New("cache miss")

const (
	CoursesTTL     = 60 * time.Minute
	ModulesTTL     = 30 * time.Minute
	AssignmentsTTL = 10 * time.Minute
	InboxTTL       = 3 * time.Minute
)

// Entry wraps a cached payload with the UTC timestamp of when it was stored.
type Entry[T any] struct {
	FetchedAt time.Time `json:"fetched_at"`
	Data      T         `json:"data"`
}

// Store manages JSON cache files inside a namespaced directory under the
// operating system's user cache directory. It is safe for concurrent use.
type Store struct {
	dir string
	mu  sync.RWMutex
}

// New creates a Store under os.UserCacheDir()/lazycanvas namespaced by a
// short SHA-256 hash of baseURL so entries from different instances do not collide.
func New(baseURL string) (*Store, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user cache dir: %w", err)
	}
	sum := sha256.Sum256([]byte(strings.TrimRight(strings.ToLower(strings.TrimSpace(baseURL)), "/")))
	namespace := hex.EncodeToString(sum[:6])
	dir := filepath.Join(root, "lazycanvas", namespace)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

// keyPath validates key against path traversal and returns its JSON file path
// inside the store directory.
func (s *Store) keyPath(key string) (string, error) {
	if key == "" || strings.ContainsAny(key, `/\`) || strings.Contains(key, "..") {
		return "", fmt.Errorf("invalid cache key %q", key)
	}
	return filepath.Join(s.dir, key+".json"), nil
}

// Get reads and decodes the entry stored under key. It returns the cached
// value, a boolean indicating whether it is still fresh within ttl, and any
// read or validation error (ErrMiss when missing or corrupted).
func Get[T any](s *Store, key string, ttl time.Duration) (T, bool, error) {
	var zero T
	if s == nil {
		return zero, false, ErrMiss
	}
	path, err := s.keyPath(key)
	if err != nil {
		return zero, false, err
	}

	s.mu.RLock()
	raw, err := os.ReadFile(path)
	s.mu.RUnlock()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return zero, false, ErrMiss
		}
		return zero, false, err
	}
	var entry Entry[T]
	if err := json.Unmarshal(raw, &entry); err != nil {
		return zero, false, ErrMiss
	}

	fresh := ttl > 0 && time.Since(entry.FetchedAt) <= ttl
	return entry.Data, fresh, nil
}

// Set serializes data with the current UTC timestamp and writes it atomically
// to key via a temporary file in the store directory followed by os.Rename.
func Set[T any](s *Store, key string, data T) error {
	if s == nil {
		return nil
	}
	path, err := s.keyPath(key)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(Entry[T]{
		FetchedAt: time.Now().UTC(),
		Data:      data,
	})
	if err != nil {
		return fmt.Errorf("marshal cache %q: %w", key, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err = os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// Fetch returns a fresh cached value for key unless forceRefresh is true.
// When the cache misses, is expired, or forceRefresh is set, it runs fn,
// stores successful results, and falls back to stale cached data if fn fails.
func Fetch[T any](s *Store, key string,
	ttl time.Duration, forceRefresh bool,
	fn func() (T, error),
) (T, error) {
	var zero T
	if s == nil {
		return fn()
	}

	var cached T
	hasCached := false
	if !forceRefresh {
		var fresh bool
		var readErr error
		cached, fresh, readErr = Get[T](s, key, ttl)
		hasCached = readErr == nil
		if hasCached && fresh {
			return cached, nil
		}
	}

	data, err := fn()
	if err != nil {
		if hasCached {
			return cached, nil
		}
		return zero, err
	}

	_ = Set(s, key, data)
	return data, nil
}

// Delete removes the cached file for key, ignoring missing entries.
func (s *Store) Delete(key string) error {
	if s == nil {
		return nil
	}
	path, err := s.keyPath(key)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Clear deletes the entire namespaced cache directory and all stored entries.
func (s *Store) Clear() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(s.dir)
}
