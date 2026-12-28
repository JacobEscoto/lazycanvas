package services

import "errors"

// CacheService exposes cache maintenance operations to the Wails frontend.
type CacheService struct{}

// Clear removes all cached Canvas responses for the configured instance.
func (s *CacheService) Clear() error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	if client.Store() == nil {
		return errors.New("local cache is unavailable")
	}
	return client.ClearCache()
}

// InvalidateCourses deletes the cached course list.
func (s *CacheService) InvalidateCourses() error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateCourses()
}

// InvalidateCourse deletes the cached metadata for a single course.
func (s *CacheService) InvalidateCourse(courseID int64) error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateCourse(courseID)
}

// InvalidateAssignments deletes the cached assignment list for courseID.
func (s *CacheService) InvalidateAssignments(courseID int64) error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateAssignments(courseID)
}

// InvalidateAssignment deletes the cached details for a single assignment.
func (s *CacheService) InvalidateAssignment(courseID, assignmentID int64) error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateAssignment(courseID, assignmentID)
}

// InvalidateModules deletes the cached modules and file listing for courseID.
func (s *CacheService) InvalidateModules(courseID int64) error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateModules(courseID)
}

// InvalidateInbox deletes both the cached unified inbox and upcoming events.
func (s *CacheService) InvalidateInbox() error {
	client, err := loadCanvasClient()
	if err != nil {
		return err
	}
	return client.InvalidateInbox()
}
