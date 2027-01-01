package services

import (
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/config"
)

// ConfigService manages local LazyCanvas configuration for the desktop UI.
type ConfigService struct {
	// OnMinimizeToTrayChange is invoked whenever the user toggles close-to-tray.
	OnMinimizeToTrayChange func(enabled bool)
	// OnPollingIntervalChange is invoked whenever the user updates the background polling interval.
	OnPollingIntervalChange func(minutes int)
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

// Save validates and persists the Canvas LMS configuration locally,
// preserving existing desktop preferences when a config file already exists.
func (s *ConfigService) Save(instituteURL, token string) error {
	cfg := config.Config{
		InstituteURL:           instituteURL,
		Token:                  token,
		PollingIntervalMinutes: config.DefaultPollingMinutes,
	}
	if existing, err := config.Load(); err == nil && existing != nil {
		cfg.MinimizeToTray = existing.MinimizeToTray
		cfg.PollingIntervalMinutes = existing.PollingIntervalMinutes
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
	if err := cfg.Save(); err != nil {
		return err
	}
	if s.OnMinimizeToTrayChange != nil {
		s.OnMinimizeToTrayChange(enabled)
	}
	return nil
}

// GetMinimizeToTray returns whether closing the window hides it to the system tray.
func (s *ConfigService) GetMinimizeToTray() bool {
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return cfg.MinimizeToTray
}

// SetPollingInterval validates and persists the background polling interval (in minutes).
// Passing 0 disables automatic polling.
func (s *ConfigService) SetPollingInterval(minutes int) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	normalized := config.NormalizePollingInterval(minutes)
	cfg.PollingIntervalMinutes = normalized
	if err := cfg.Save(); err != nil {
		return err
	}
	if s.OnPollingIntervalChange != nil {
		s.OnPollingIntervalChange(normalized)
	}
	return nil
}

// GetPollingInterval returns the configured background polling interval in minutes.
// Returns 0 when polling is disabled.
func (s *ConfigService) GetPollingInterval() int {
	cfg, err := config.Load()
	if err != nil {
		return config.DefaultPollingMinutes
	}
	return config.NormalizePollingInterval(cfg.PollingIntervalMinutes)
}
