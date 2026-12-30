package services

import (
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/config"
)

// ConfigService manages local LazyCanvas configuration for the desktop UI.
type ConfigService struct {
	// OnMinimizeToTrayChange is invoked whenever the user toggles close-to-tray.
	OnMinimizeToTrayChange func(enabled bool)
}

// HasConfig reports whether a local configuration file already exists.
func (s *ConfigService) HasConfig() (bool, error) {
	exists, err := config.HasConfig()
	if err != nil {
		return false, fmt.Errorf("failed to check the configuration: %w", err)
	}
	return exists, nil
}

// Load returns the saved Canvas LMS configuration.
func (s *ConfigService) Load() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}
	return cfg, nil
}

// Save validates and persists the Canvas LMS configuration locally.
func (s *ConfigService) Save(instituteURL, token string) error {
	cfg := config.Config{
		InstituteURL: instituteURL,
		Token:        token,
	}
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}
	return nil
}

// SetMinimizeToTray persists whether closing the window hides it to the system tray.
func (s *ConfigService) SetMinimizeToTray(enabled bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.MinimizeToTray = enabled
	if s.OnMinimizeToTrayChange != nil {
		s.OnMinimizeToTrayChange(enabled)
	}
	return cfg.Save()
}

// GetMinimizeToTray returns whether closing the window hides it to the system tray.
func (s *ConfigService) GetMinimizeToTray() bool {
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return cfg.MinimizeToTray
}
