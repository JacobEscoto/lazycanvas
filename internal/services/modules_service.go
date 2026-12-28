package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
)

const downloadBatchTimeout = 5 * time.Minute

// ModulesService exposes Canvas LMS course module browsing and batch downloads to Wails.
type ModulesService struct {
	OnProgress func(progress canvas.DownloadProgress)
	SelectDir  func() (string, error)
}

// GetModules returns the modules and resolved file metadata for a given course.
func (s *ModulesService) GetModules(courseID int64) ([]*canvas.Module, error) {
	if courseID <= 0 {
		return nil, errors.New("course ID must be greater than zero")
	}

	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
	defer cancel()

	modules, err := client.GetModules(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch modules for course %d: %w", courseID, err)
	}
	return modules, nil
}

// DownloadFiles downloads the selected files into targetDir
func (s *ModulesService) DownloadFiles(files []*canvas.ModuleFile,
	targetDir string, organizeByModule bool,
) ([]canvas.DownloadProgress, error) {
	if len(files) == 0 {
		return []canvas.DownloadProgress{}, nil
	}
	if targetDir == "" {
		return nil, errors.New("target directory is required")
	}

	client, err := loadCanvasClient()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), downloadBatchTimeout)
	defer cancel()

	results := client.DownloadFiles(ctx, files, targetDir, organizeByModule, s.OnProgress)
	return results, nil
}

// SelectDownloadDir opens the native OS directory picker and returns the selected path.
// Returns an empty string if the user cancels the dialog.
func (s *ModulesService) SelectDownloadDir() (string, error) {
	if s.SelectDir == nil {
		return "", errors.New("directory picker is not configured")
	}
	return s.SelectDir()
}
