package watcher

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
	dueSoonWindow = 24 * time.Hour
	seenFileName  = "notified_events.json"
)

// Watcher polls Canvas data in the background, keeps the local cache fresh,
// sends native notifications once per newly approaching deadline, and notifies
// listeners when cached data has been updated.
type Watcher struct {
	loadClient func() (*canvas.CachedClient, error)
	interval   time.Duration
	intervalCh chan time.Duration
	OnUpdated  func(kind string)
	seen       map[string]bool
	seeded     bool
}

// NewWatcher creates a background watcher. Passing interval <= 0 starts it paused.
func NewWatcher(loadClient func() (*canvas.CachedClient, error), interval time.Duration) *Watcher {
	if interval < 0 {
		interval = 0
	}
	w := &Watcher{
		loadClient: loadClient,
		interval:   interval,
		intervalCh: make(chan time.Duration, 1),
		seen:       make(map[string]bool),
	}
	w.loadSeen()
	return w
}

// SetInterval updates the polling interval dynamically. Passing <= 0 pauses polling.
func (w *Watcher) SetInterval(d time.Duration) {
	if d < 0 {
		d = 0
	}
	select {
	case w.intervalCh <- d:
	default:
		// Replace any pending unread update with the latest value.
		<-w.intervalCh
		w.intervalCh <- d
	}
}

// Start runs the polling loop until ctx is cancelled.
func (w *Watcher) Start(ctx context.Context) {
	var ticker *time.Ticker
	var tickCh <-chan time.Time

	applyInterval := func(d time.Duration) {
		if ticker != nil {
			ticker.Stop()
			ticker = nil
			tickCh = nil
		}
		w.interval = d
		if d > 0 {
			ticker = time.NewTicker(d)
			tickCh = ticker.C
		}
	}

	// Only run an initial check if polling is enabled.
	if w.interval > 0 {
		w.check(ctx)
	}
	applyInterval(w.interval)
	defer func() {
		if ticker != nil {
			ticker.Stop()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case d := <-w.intervalCh:
			applyInterval(d)
		case <-tickCh:
			w.check(ctx)
		}
	}
}

// CheckNow triggers an immediate background refresh without resetting the ticker.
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

	// 1. Refresh upcoming events and send approaching deadline notifications.
	calCtx, calCancel := context.WithTimeout(ctx, canvas.DefaultTimeout)
	events, calErr := client.GetCalendarEvents(calCtx, 2, true)
	calCancel()
	if calErr == nil {
		w.notifyUpcoming(events)
		w.emitUpdated("calendar")
	}

	// 2. Refresh prioritized next actions cache.
	nextCtx, nextCancel := context.WithTimeout(ctx, canvas.DefaultTimeout)
	_, nextErr := client.GetNextActions(nextCtx, 0, true)
	nextCancel()
	if nextErr == nil {
		w.emitUpdated("next_actions")
	}

	// 3. Refresh inbox cache.
	inboxCtx, inboxCancel := context.WithTimeout(ctx, canvas.DefaultTimeout)
	_, inboxErr := client.GetInbox(inboxCtx, true)
	inboxCancel()
	if inboxErr == nil {
		w.emitUpdated("inbox")
	}
}

func (w *Watcher) emitUpdated(kind string) {
	if w.OnUpdated != nil {
		w.OnUpdated(kind)
	}
}

func (w *Watcher) notifyUpcoming(events []*canvas.CalendarEvent) {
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
