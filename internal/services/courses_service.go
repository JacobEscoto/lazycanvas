package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// CoursesService exposes Canvas LMS course operations to the Wails frontend.
type CoursesService struct{}

// GetCourses returns the active courses enrolled by the student.
func (s *CoursesService) GetCourses() ([]*canvas.Course, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	courses, err := client.GetCourses(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch courses: %w", err)
	}
	return courses, nil
}

// GetCourseByID returns metadata for a single course by ID.
func (s *CoursesService) GetCourseByID(id int64) (*canvas.Course, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	course, err := client.GetCourseByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch course %d: %w", id, err)
	}
	return course, nil
}
