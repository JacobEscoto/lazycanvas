package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// CoursesService exposes Canvas LMS course operations to the Wails frontend.
type CoursesService struct{}

// getCourses fetches the active courses using the shared cached client.
func (s *CoursesService) getCourses(forceRefresh bool) ([]*canvas.Course, error) {
	client, err := LoadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	courses, err := client.GetCourses(ctx, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch courses: %w", err)
	}
	return courses, nil
}

// GetCourses returns the active courses enrolled by the student, using fresh cached data when available.
func (s *CoursesService) GetCourses() ([]*canvas.Course, error) {
	return s.getCourses(false)
}

// RefreshCourses bypasses the local cache and fetches fresh courses from Canvas.
func (s *CoursesService) RefreshCourses() ([]*canvas.Course, error) {
	return s.getCourses(true)
}

// getCourseByID fetches metadata for a single course using the shared cached client.
func (s *CoursesService) getCourseByID(id int64, forceRefresh bool) (*canvas.Course, error) {
	client, err := LoadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	course, err := client.GetCourseByID(ctx, id, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch course %d: %w", id, err)
	}
	return course, nil
}

// GetCourseByID returns metadata for a single course by ID, using fresh cached data when available.
func (s *CoursesService) GetCourseByID(id int64) (*canvas.Course, error) {
	return s.getCourseByID(id, false)
}

// RefreshCourseByID bypasses the local cache and fetches fresh metadata for a single course by ID.
func (s *CoursesService) RefreshCourseByID(id int64) (*canvas.Course, error) {
	return s.getCourseByID(id, true)
}
