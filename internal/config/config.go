// Package config retrieves the path and configuration file for lazycanvas.
// It reads, saves, and verifies the configuration format.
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

	"github.com/zalando/go-keyring"
)

// Config represents the app's configuration, containing the Canvas LMS base URL,
// access token, and desktop preferences. When the OS keyring is available, Token
// is kept out of config.json and persisted in the keyring instead.
type Config struct {
	InstituteURL           string `json:"base_url"`
	Token                  string `json:"token,omitempty"`
	MinimizeToTray         bool   `json:"minimize_to_tray"`
	PollingIntervalMinutes int    `json:"polling_interval_minutes"`
	// TokenStorage reports where Token was loaded from or saved to ("keyring", "file", or "env").
	TokenStorage string `json:"-"`
}

const (
	AppDir                = "lazycanvas"
	ConfigFile            = "config.json"
	DefaultBaseURL        = "https://canvas.instructure.com/api/v1"
	DefaultPollingMinutes = 30
	EnvTokenKey           = "LAZYCANVAS_TOKEN"

	keyringService = "lazycanvas"
	keyringUser    = "canvas_token"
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

func NormalizePollingInterval(minutes int) int {
	if minutes <= 0 {
		return 0
	}
	if minutes < 10 {
		return 10
	}
	if minutes > 60 {
		return 60
	}
	return minutes
}

// Load gets the current user configuration, including institute URL and Canvas LMS access token.
// Token resolution order: LAZYCANVAS_TOKEN env var -> OS keyring -> legacy config.json (auto-migrated).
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

	cfg := Config{
		PollingIntervalMinutes: DefaultPollingMinutes,
	}
	cfgDir, err := appConfigDir()
	if err != nil {
		return nil, fmt.Errorf("error reading the app's configuration directory: %w", err)
	}
	cfgFile := filepath.Join(cfgDir, ConfigFile)
	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return nil, fmt.Errorf("error reading the configuration file: %w", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %w", err)
	}
	if strings.TrimSpace(cfg.InstituteURL) == "" {
		return nil, errors.New("the institute's URL cannot be empty")
	}
	if !isValidURL(cfg.InstituteURL) {
		return nil, errors.New("the institute's URL must be valid")
	}

	fileToken := strings.TrimSpace(cfg.Token)

	if envToken := strings.TrimSpace(os.Getenv(EnvTokenKey)); envToken != "" {
		cfg.Token = envToken
		cfg.TokenStorage = "env"
	} else if krToken, krErr := keyring.Get(keyringService, keyringUser); krErr == nil && strings.TrimSpace(krToken) != "" {
		cfg.Token = strings.TrimSpace(krToken)
		cfg.TokenStorage = "keyring"
		// Scrub leftover plaintext token from config.json if present.
		if fileToken != "" {
			_ = writeConfigFile(cfg, false)
		}
	} else if fileToken != "" {
		cfg.Token = fileToken
		// Attempt transparent migration from legacy config.json into the OS keyring.
		if setErr := keyring.Set(keyringService, keyringUser, fileToken); setErr == nil {
			cfg.TokenStorage = "keyring"
			_ = writeConfigFile(cfg, false)
		} else {
			cfg.TokenStorage = "file"
		}
	}

	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("the token cannot be empty")
	}
	cfg.PollingIntervalMinutes = NormalizePollingInterval(cfg.PollingIntervalMinutes)
	return &cfg, nil
}

// Save persists the configuration to disk. It stores Token in the OS keyring
// whenever available and falls back to config.json (0600) if no keyring service exists.
func (c *Config) Save() error {
	if c == nil {
		return errors.New("the configuration cannot be empty or null")
	}
	if strings.TrimSpace(c.InstituteURL) == "" {
		return errors.New("the institute's URL cannot be empty")
	}
	if !isValidURL(c.InstituteURL) {
		return errors.New("the institute's URL is not valid")
	}
	if strings.TrimSpace(c.Token) == "" {
		return errors.New("the access token cannot be empty")
	}
	if err := scaffold(); err != nil {
		return fmt.Errorf("error while saving the configuration file: %w", err)
	}

	c.InstituteURL = strings.TrimRight(strings.TrimSpace(c.InstituteURL), "/")
	c.Token = strings.TrimSpace(c.Token)
	c.PollingIntervalMinutes = NormalizePollingInterval(c.PollingIntervalMinutes)

	includeTokenInFile := false
	if err := keyring.Set(keyringService, keyringUser, c.Token); err == nil {
		c.TokenStorage = "keyring"
	} else {
		includeTokenInFile = true
		c.TokenStorage = "file"
	}

	return writeConfigFile(*c, includeTokenInFile)
}

func writeConfigFile(cfg Config, includeToken bool) error {
	cfgDir, err := appConfigDir()
	if err != nil {
		return fmt.Errorf("error while getting the configuration directory: %w", err)
	}
	diskCfg := cfg
	if !includeToken {
		diskCfg.Token = ""
	}
	tempCfgFile := filepath.Join(cfgDir, "config-temp.json")
	data, err := json.Marshal(diskCfg)
	if err != nil {
		return fmt.Errorf("error marshalling JSON: %w", err)
	}
	if writeErr := os.WriteFile(tempCfgFile, data, 0o600); writeErr != nil {
		return fmt.Errorf("error writing the data to the file: %w", writeErr)
	}

	finalCfgFile := filepath.Join(cfgDir, ConfigFile)
	if fileInfo, err := os.Stat(finalCfgFile); err == nil {
		if fileInfo.IsDir() {
			if rmErr := os.Remove(tempCfgFile); rmErr != nil {
				return fmt.Errorf("configuration file is a directory and failed to remove temporary file: %w", errors.Join(rmErr, err))
			}
			return errors.New("the configuration file cannot be a directory")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("error while getting the file information: %w", err)
	}
	if renameErr := os.Rename(tempCfgFile, finalCfgFile); renameErr != nil {
		if removeErr := os.Remove(tempCfgFile); removeErr != nil {
			return fmt.Errorf("error saving the configuration file: %w", errors.Join(renameErr, removeErr))
		}
		return fmt.Errorf("error saving the configuration file: %w", renameErr)
	}
	return nil
}

// appConfigDir returns the default app configuration directory.
func appConfigDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, AppDir), nil
}

// isValidURL checks if the url has valid tags and multiple subdomains.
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
