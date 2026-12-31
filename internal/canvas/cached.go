package canvas

import (
	"context"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/cache"
)

const (
	cacheKeyCourses     = "courses"
	cacheKeyInbox       = "inbox"
	cacheKeyUpcoming    = "upcoming"
	cacheKeyNextActions = "next_actions"
)

// courseCacheKey returns the cache key for a single course's metadata.
func courseCacheKey(courseID int64) string {
	return fmt.Sprintf("course_%d", courseID)
}

// assignmentsCacheKey returns the cache key for a course's assignments list.
func assignmentsCacheKey(courseID int64) string {
	return fmt.Sprintf("assignments_%d", courseID)
}

// assignmentCacheKey returns the cache key for a single assignment's details.
func assignmentCacheKey(courseID, assignmentID int64) string {
	return fmt.Sprintf("assignment_%d_%d", courseID, assignmentID)
}

// modulesCacheKey returns the cache key for a course's modules and file listing.
func modulesCacheKey(courseID int64) string {
	return fmt.Sprintf("modules_%d", courseID)
}

// CachedClient wraps a pure Canvas API Client with a file-based JSON cache.
// When store is nil, read methods bypass caching and call the API directly.
type CachedClient struct {
	client *Client
	store  *cache.Store
}

// NewCachedClient creates a CachedClient backed by client and store.
// Passing a nil store disables caching gracefully without failing calls.
func NewCachedClient(client *Client, store *cache.Store) *CachedClient {
	return &CachedClient{
		client: client,
		store:  store,
	}
}

func (c *CachedClient) Client() *Client {
	return c.client
}

func (c *CachedClient) Store() *cache.Store {
	return c.store
}

// GetCourses returns the user's courses, serving fresh cached data unless
// forceRefresh is true.
func (c *CachedClient) GetCourses(ctx context.Context, forceRefresh bool) ([]*Course, error) {
	return cache.Fetch(c.store, cacheKeyCourses, cache.CoursesTTL, forceRefresh, func() ([]*Course, error) {
		return c.client.GetCourses(ctx)
	})
}

// GetCourseByID returns the details for a single course, using the local cache
// unless it has expired or forceRefresh is true.
func (c *CachedClient) GetCourseByID(ctx context.Context, courseID int64, forceRefresh bool) (*Course, error) {
	key := courseCacheKey(courseID)
	return cache.Fetch(c.store, key, cache.CoursesTTL, forceRefresh, func() (*Course, error) {
		return c.client.GetCourseByID(ctx, courseID)
	})
}

// GetAssignments returns all assignments for courseID, using the local cache
// unless it has expired or forceRefresh is true.
func (c *CachedClient) GetAssignments(ctx context.Context, courseID int64, forceRefresh bool) ([]*Assignment, error) {
	key := assignmentsCacheKey(courseID)
	return cache.Fetch(c.store, key, cache.AssignmentsTTL, forceRefresh, func() ([]*Assignment, error) {
		return c.client.GetAssignments(ctx, courseID)
	})
}

// GetAssignmentByID returns full details for a single assignment, using the
// local cache unless it has expired or forceRefresh is true.
func (c *CachedClient) GetAssignmentByID(ctx context.Context, courseID, assignmentID int64, forceRefresh bool) (*Assignment, error) {
	key := assignmentCacheKey(courseID, assignmentID)
	return cache.Fetch(c.store, key, cache.AssignmentsTTL, forceRefresh, func() (*Assignment, error) {
		return c.client.GetAssignmentByID(ctx, courseID, assignmentID)
	})
}

// GetModules returns the modules and downloadable file metadata for courseID,
// using the local cache unless it has expired or forceRefresh is true.
func (c *CachedClient) GetModules(ctx context.Context, courseID int64, forceRefresh bool) ([]*Module, error) {
	key := modulesCacheKey(courseID)
	return cache.Fetch(c.store, key, cache.ModulesTTL, forceRefresh, func() ([]*Module, error) {
		return c.client.GetModules(ctx, courseID)
	})
}

// GetInbox returns unified inbox items (activity stream and upcoming events),
// using the local cache unless it has expired or forceRefresh is true.
func (c *CachedClient) GetInbox(ctx context.Context, forceRefresh bool) ([]*InboxItem, error) {
	return cache.Fetch(c.store, cacheKeyInbox, cache.InboxTTL, forceRefresh, func() ([]*InboxItem, error) {
		return c.client.GetInbox(ctx)
	})
}

// GetUpcomingEvents returns upcoming calendar events and due assignments,
// using the local cache unless it has expired or forceRefresh is true.
func (c *CachedClient) GetUpcomingEvents(ctx context.Context, forceRefresh bool) ([]*InboxItem, error) {
	return cache.Fetch(c.store, cacheKeyUpcoming, cache.InboxTTL, forceRefresh, func() ([]*InboxItem, error) {
		return c.client.GetUpcomingEvents(ctx)
	})
}

// GetNextActions returns prioritized action items using the local cache unless
// it has expired or forceRefresh is true. When days > 0, only items due up to
// now + days (plus overdue/missing items) are included.
func (c *CachedClient) GetNextActions(ctx context.Context, days int, forceRefresh bool) ([]*ActionItem, error) {
	items, err := cache.Fetch(c.store, cacheKeyNextActions, cache.InboxTTL, forceRefresh, func() ([]*ActionItem, error) {
		return c.client.GetNextActions(ctx, 0)
	})
	if err != nil {
		return nil, err
	}
	if days <= 0 {
		return items, nil
	}

	cutoff := time.Now().AddDate(0, 0, days)
	filtered := make([]*ActionItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		if item.DueAt == nil || !item.DueAt.After(cutoff) {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
}

// InvalidateCourses removes the cached course list.
func (c *CachedClient) InvalidateCourses() error {
	return c.store.Delete(cacheKeyCourses)
}

// InvalidateCourse removes the cached details for a single course.
func (c *CachedClient) InvalidateCourse(courseID int64) error {
	return c.store.Delete(courseCacheKey(courseID))
}

// InvalidateAssignments removes the cached assignments list for courseID.
// Individual cached assignment details expire on their own TTL or can be
// removed with InvalidateAssignment.
func (c *CachedClient) InvalidateAssignments(courseID int64) error {
	return c.store.Delete(assignmentsCacheKey(courseID))
}

// InvalidateAssignment removes the cached details for a single assignment.
func (c *CachedClient) InvalidateAssignment(courseID, assignmentID int64) error {
	return c.store.Delete(assignmentCacheKey(courseID, assignmentID))
}

// InvalidateModules removes the cached module listing for courseID.
func (c *CachedClient) InvalidateModules(courseID int64) error {
	return c.store.Delete(modulesCacheKey(courseID))
}

// InvalidateInbox removes both the cached unified inbox and upcoming events.
func (c *CachedClient) InvalidateInbox() error {
	if err := c.store.Delete(cacheKeyInbox); err != nil {
		return err
	}
	return c.store.Delete(cacheKeyUpcoming)
}

// InvalidateNextActions removes the cached next actions queue.
func (c *CachedClient) InvalidateNextActions() error {
	return c.store.Delete(cacheKeyNextActions)
}

// ClearCache deletes all cached entries stored for the current Canvas instance.
func (c *CachedClient) ClearCache() error {
	return c.store.Clear()
}

// PeekCourses returns courses currently stored in the local cache without
// contacting the Canvas API, ignoring TTL expiration. It is intended for
// non-blocking consumers such as shell completion and works with a nil client.
func (c *CachedClient) PeekCourses() ([]*Course, error) {
	if c == nil || c.store == nil {
		return nil, cache.ErrMiss
	}
	courses, _, err := cache.Get[[]*Course](c.store, cacheKeyCourses, cache.CoursesTTL)
	if err != nil {
		return nil, err
	}
	return courses, nil
}

// PeekAssignments returns assignments for courseID currently stored in the
// local cache without contacting the Canvas APIm ignoring TTL expiration.
// It is intended for non-blocking consumers such as shell completion and works
// with a nil client.
func (c *CachedClient) PeekAssignments(courseID int64) ([]*Assignment, error) {
	if c == nil || c.store == nil {
		return nil, cache.ErrMiss
	}
	assignments, _, err := cache.Get[[]*Assignment](c.store, assignmentsCacheKey(courseID), cache.AssignmentsTTL)
	if err != nil {
		return nil, err
	}
	return assignments, nil
}
