package services

import (
	"context"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

// AssignmentsService exposes Canvas LMS assignment operations to the Wails frontend.
type AssignmentsService struct{}

// GetAssignments returns the assignments for a given course ID.
func (s *AssignmentsService) GetAssignments(courseID int64) ([]*canvas.Assignment, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	assignments, err := client.GetAssignments(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assignments for course %d: %w", courseID, err)
	}
	return assignments, nil
}

// GetAssignmentByID returns details for a single assignment within a course.
func (s *AssignmentsService) GetAssignmentByID(courseID, assignmentID int64) (*canvas.Assignment, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	assignment, err := client.GetAssignmentByID(ctx, courseID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assignment %d for course %d: %w", assignmentID, courseID, err)
	}
	return assignment, nil
}
