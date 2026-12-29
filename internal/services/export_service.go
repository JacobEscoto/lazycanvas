package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/export"
)

// ExportService exposes Canvas LMS export operations to the Wails frontend.
type ExportService struct {
	SelectSaveFile func(defaultFilename string) (string, error)
}

// SelectGradesSavePath opens the native save dialog for a course's .xlsx export.
func (s *ExportService) SelectGradesSavePath(defaultFilename string) (string, error) {
	if s.SelectSaveFile == nil {
		return "", errors.New("save file dialog is not configured")
	}
	return s.SelectSaveFile(defaultFilename)
}

// ExportCourseGrades exports a course's grades to an .xlsx file using cached
// data when available.
func (s *ExportService) ExportCourseGrades(courseID int64, outputPath string) (*export.GradeExportResult, error) {
	return s.exportCourseGrades(courseID, outputPath, false)
}

// RefreshAndExportCourseGrades bypasses the cache before exporting a course's
// grades to an .xlsx file.
func (s *ExportService) RefreshAndExportCourseGrades(courseID int64, outputPath string) (*export.GradeExportResult, error) {
	return s.exportCourseGrades(courseID, outputPath, true)
}

// exportCourseGrades runs the export with the requested cache-refresh behavior.
func (s *ExportService) exportCourseGrades(courseID int64, outputPath string, forceRefresh bool) (*export.GradeExportResult, error) {
	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	res, err := export.ExportCourseGrades(ctx, client, export.GradeExportOptions{
		CourseID:     courseID,
		OutputPath:   outputPath,
		Format:       export.FormatXLSX,
		ForceRefresh: forceRefresh,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to export grades for course %d: %w", courseID, err)
	}
	return res, nil
}
