package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

const (
	defaultInterval = 30 * time.Minute
	dueSoonWindow   = 24 * time.Hour
	seenFileName    = "notified_events.json"
)

// Watcher polls upcoming Canvas events in the background and sends native
// notifications once per newly approaching deadline.
type Watcher struct {
	loadClient func() (*canvas.CachedClient, error)
	interval   time.Duration
	seen       map[string]bool
	seeded     bool
}

// NewWatcher creates a background notification watcher.
func NewWatcher(loadClient func() (*canvas.CachedClient, error), interval time.Duration) *Watcher {
	if interval <= 0 {
		interval = defaultInterval
	}
	w := &Watcher{
		loadClient: loadClient,
		interval:   interval,
		seen:       make(map[string]bool),
	}
	w.loadSeen()
	return w
}

// Start runs the polling loop until ctx is cancelled.
func (w *Watcher) Start(ctx context.Context) {
	// Initial check right after startup seed state if needed.
	w.check(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.check(ctx)
		}
	}
}

// CheckNow triggers an immediate check.
func (w *Watcher) CheckNow(ctx context.Context) {
	w.check(ctx)
}

func seenPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazycanvas", seenFileName), nil
}

func (w *Watcher) check(ctx context.Context) {
	client, err := w.loadClient()
	if err != nil || client == nil {
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, canvas.DefaultTimeout)
	defer cancel()

	events, err := client.GetCalendarEvents(reqCtx, 2, true)
	if err != nil {
		return
	}

	now := time.Now()
	changed := false

	for _, ev := range events {
		if ev == nil || ev.DueAt == nil {
			continue
		}
		remaining := time.Until(*ev.DueAt)
		if remaining <= 0 || remaining > dueSoonWindow {
			continue
		}

		key := fmt.Sprintf("%s:%d:%s", ev.Type, ev.ID, ev.DueAt.UTC().Format(time.RFC3339))
		if w.seen[key] {
			continue
		}

		w.seen[key] = true
		changed = true

		// Skip notifying on the first run to avoid spamming existing items.
		if !w.seeded {
			continue
		}

		dueLabel := ev.DueAt.Local().Format("15:04")
		if ev.DueAt.Local().Day() != now.Day() {
			dueLabel = ev.DueAt.Local().Format("Mon 15:04")
		}
		_ = Send("Upcoming deadline", fmt.Sprintf("%s (due %s)", ev.Title, dueLabel))
	}

	if !w.seeded {
		w.seeded = true
		changed = true
	}

	if changed {
		w.saveSeen()
	}
}

func (w *Watcher) loadSeen() {
	path, err := seenPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, &w.seen); err == nil {
		w.seeded = true
	}
}

func (w *Watcher) saveSeen() {
	path, err := seenPath()
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if data, err := json.Marshal(w.seen); err == nil {
		_ = os.WriteFile(path, data, 0o644)
	}
}
