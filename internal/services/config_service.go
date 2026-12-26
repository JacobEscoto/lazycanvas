package services

import (
	"fmt"

	"github.com/JacobEscoto/lazycanvas/internal/config"
)

// ConfigService manages local LazyCanvas configuration for the desktop UI.
type ConfigService struct{}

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
