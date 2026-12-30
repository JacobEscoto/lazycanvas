// Package services exposes LazyCanvas domain operations to the Wails frontend.
package services

import (
	"fmt"
	"strings"
	"sync"

	"github.com/JacobEscoto/lazycanvas/internal/cache"
	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/config"
)

var (
	cacheMu     sync.Mutex
	cachedURL   string
	cachedStore *cache.Store
)

// sharedCacheStore returns a process-wide cache Store for instituteURL,
// recreating it only when the URL changes so concurrent GUI calls share the
// same Store mutex. If initialization fails, it returns nil to disable caching.
func sharedCacheStore(instituteURL string) *cache.Store {
	normalized := strings.TrimRight(strings.ToLower(strings.TrimSpace(instituteURL)), "/")

	cacheMu.Lock()
	defer cacheMu.Unlock()

	if cachedStore != nil && cachedURL == normalized {
		return cachedStore
	}

	store, err := cache.New(instituteURL)
	if err != nil {
		cachedStore = nil
		cachedURL = ""
		return nil
	}
	cachedStore = store
	cachedURL = normalized
	return store
}

// LoadCanvasClient validates the local configuration, builds a Canvas API
// client, and wraps it with the shared JSON cache Store.
func LoadCanvasClient() (*canvas.CachedClient, error) {
	exists, err := config.HasConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to check configuration: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("no configuration file found; initialize configuration first")
	}

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	client, err := canvas.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Canvas client: %w", err)
	}

	return canvas.NewCachedClient(client, sharedCacheStore(cfg.InstituteURL)), nil
}
