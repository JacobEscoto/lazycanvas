// Package canvas represents the Canvas LMS client via the official API.
// It retrieves the current courses and assignments
// to which the user is subscribed.
package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/config"
)

type Client struct {
	BaseURL       string
	HTTPClient    *http.Client
	Authorization string
}

const DefaultTimeout = time.Second * 15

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
	c.HTTPClient = &http.Client{Timeout: DefaultTimeout}
	c.Authorization = "Bearer " + cfg.Token
	return c, nil
}

// doRequest sets up the URL, add the token, executes the request, checks the state
// and decodes the JSON response in `out`.
// It is helpful for any HTTP request to the Canvas LMS API.
func (c *Client) doRequest(ctx context.Context, method, endpoint string, query url.Values, out any) error {
	fullURL := strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(endpoint, "/")
	parsedURL, err := url.Parse(fullURL)
	if err != nil {
		return fmt.Errorf("error parsing the request URL %q: %w", endpoint, err)
	}
	if len(query) > 0 {
		parsedURL.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, parsedURL.String(), nil)
	if err != nil {
		return fmt.Errorf("error creating the HTTP request: %w", err)
	}
	req.Header.Set("Authorization", c.Authorization)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "LazyCanvas")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("error executing the request to %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("canvas API error (%d) on %s: %s", resp.StatusCode, endpoint, strings.TrimSpace(string(body)))
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("error decoding JSON response from %s: %w", endpoint, err)
		}
	}
	return nil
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
