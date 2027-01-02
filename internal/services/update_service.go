package services

import (
	"context"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/updater"
)

// UpdateProgress reports download progress for the self-updater
type UpdateProgress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
	Percent    int   `json:"percent"`
}

// UpdateService exposes release update checks and self-updates to Wails.
type UpdateService struct {
	OnProgress func(UpdateProgress)
	OnQuit     func()
}

// GetCurrentVersion returns the compiled version string.
func (s *UpdateService) GetCurrentVersion() string {
	return updater.Version
}

// CheckForUpdates checks GitHub Releases using the 24-hour cache when available.
func (s *UpdateService) CheckForUpdates(forceRefresh bool) (*updater.Info, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	info, err := updater.Check(ctx, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to check for updates: %w", err)
	}
	return info, nil
}

// ApplyUpdate downloads, verifies SHA-256, and atomically replaces the desktop binary.
func (s *UpdateService) ApplyUpdate() (*updater.ApplyResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute+30*time.Second)
	defer cancel()

	var progressFn updater.ProgressFunc
	if s.OnProgress != nil {
		lastPercent := -1
		progressFn = func(downloaded, total int64) {
			percent := 0
			if total > 0 {
				percent = int((downloaded * 100) / total)
			}

			if percent == lastPercent && downloaded != total {
				return
			}
			lastPercent = percent
			s.OnProgress(UpdateProgress{
				Downloaded: downloaded,
				Total:      total,
				Percent:    percent,
			})
		}
	}

	result, err := updater.Apply(ctx, updater.TargetDesktop, progressFn)
	if err != nil {
		return nil, fmt.Errorf("failed to apply update: %w", err)
	}
	if result.InstallerLaunched && s.OnQuit != nil {
		go func() {
			time.Sleep(1500 * time.Millisecond)
			s.OnQuit()
		}()
	}

	return result, nil
}
