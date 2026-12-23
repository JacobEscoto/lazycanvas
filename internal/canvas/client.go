package canvas

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/config"
)

type Client struct {
	BaseURL       string
	HTTPClient    *http.Client
	Authorization string
}

// NewClient creates a client instance using a HTTP client
// and the configured institution URL.
func NewClient(cfg *config.Config) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("the configuration cannot be empty")
	}
	newURL, err := normalizeURL(cfg.InstituteURL)
	if err != nil {
		return nil, fmt.Errorf("error while normalizing the base URL: %w", err)
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("the token cannot be empty")
	}
	c := &Client{}
	c.BaseURL = newURL
	c.HTTPClient = &http.Client{Timeout: time.Second * 15}
	c.Authorization = "Bearer " + cfg.Token
	return c, nil
}

// normalizeURL validates that the URL is not empty, add the API path,
// and ensure that no more than one exists.
func normalizeURL(u string) (string, error) {
	if strings.TrimSpace(u) == "" {
		return "", errors.New("the institute's URL cannot be empty")
	}
	normalizedURL := strings.TrimRight(strings.TrimSpace(u), "/")
	if !strings.HasSuffix(normalizedURL, "/api/v1") {
		normalizedURL = normalizedURL + "/api/v1"
	}
	if strings.Count(normalizedURL, "/api/v1") > 1 {
		return "", errors.New("the URL cannot contain the API path twice")
	}
	return normalizedURL, nil
}
