// Package config hola mundo
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Config struct {
	InstituteURL string `json:"base_url"`
	Token        string `json:"token,omitempty"`
}

const (
	AppDir         = "lazycanvas"
	ConfigFile     = "config.json"
	DefaultBaseURL = "https://canvas.instructure.com/api/v1"
)

var ErrMissingConfig = errors.New("the configuration file does not exists in the current configuration directory")

// scaffold creates the configuration directory for lazycanvas if it does not exists.
func scaffold() error {
	appCfgDir, err := appConfigDir()
	if err != nil {
		return fmt.Errorf("error getting the default OS configuration directory: %w", err)
	}
	err = os.MkdirAll(appCfgDir, 0o700)
	if err != nil {
		return fmt.Errorf("error while setting up lazycanvas configuration directory: %w", err)
	}
	return nil
}

// HasConfig checks if a configuration file already exists in the directory.
func HasConfig() (bool, error) {
	cfgDir, err := appConfigDir()
	if err != nil {
		return false, err
	}
	configFile := filepath.Join(cfgDir, ConfigFile)
	fileInfo, err := os.Stat(configFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	if fileInfo.IsDir() {
		return false, fmt.Errorf("the configuration directory does not contain the configuration file. Instead, it contains a directory with the same name as %s", ConfigFile)
	}
	return true, nil
}

// Load gets the current user configuration, including institute URL and Canvas LMS access token.
func Load() (*Config, error) {
	cfgExists, err := HasConfig()
	if err != nil {
		return nil, fmt.Errorf("error checking if a configuration file already exists: %w", err)
	}
	if !cfgExists {
		if scaffErr := scaffold(); scaffErr != nil {
			return nil, fmt.Errorf("error while scaffolding the configuration directory for lazycanvas: %w", scaffErr)
		}
		return nil, ErrMissingConfig
	}

	var cfg Config
	cfgDir, err := appConfigDir()
	if err != nil {
		return nil, fmt.Errorf("error reading the app's configuration directory: %w", err)
	}
	cfgFile := filepath.Join(cfgDir, ConfigFile)
	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return nil, fmt.Errorf("error reading the configuration file: %w", err)
	}
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %w", err)
	}
	if strings.TrimSpace(cfg.InstituteURL) == "" {
		return nil, errors.New("the institute URL cannot be empty")
	}
	// checks if the URL is valid
	if !isValidURL(cfg.InstituteURL) {
		return nil, errors.New("the institute URL must be valid")
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("the token cannot be empty")
	}
	return &cfg, nil
}

// appConfigDir returns the default app configuration directory.
func appConfigDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, AppDir), nil
}

// isValidURL checks if the url has valid tags and multiple subdomains
func isValidURL(u string) bool {
	parsedURL, err := url.Parse(u)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return false
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}

	domainPattern := `^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`
	match, _ := regexp.MatchString(domainPattern, parsedURL.Host)
	return match
}
