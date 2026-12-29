package services

import (
	"context"
	"fmt"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/updater"
)

// UpdateService exposes release update checks to the Wails frontend.
type UpdateService struct{}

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
