// Package updater checks GitHub Releases for newer versions of LazyCanvas
// using a local 24-hour cache to stay within unauthenticated API rate limits.
package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var Version = "dev"

const (
	defaultRepo     = "JacobEscoto/lazycanvas"
	cacheTTL        = 24 * time.Hour
	requestTimeout  = 10 * time.Second
	cacheFileName   = "update_check.json"
	userAgentHeader = "LazyCanvas-Updater"
)

// Info describes the result of a release check.
type Info struct {
	CurrentVersion  string    `json:"current_version"`
	LatestVersion   string    `json:"latest_version"`
	UpdateAvailable bool      `json:"update_available"`
	ReleaseURL      string    `json:"release_url"`
	ReleaseNotes    string    `json:"release_notes,omitempty"`
	AssetName       string    `json:"asset_name,omitempty"`
	AssetURL        string    `json:"asset_url,omitempty"`
	ChecksumURL     string    `json:"checksum_url,omitempty"`
	CanAutoUpdate   bool      `json:"can_auto_update"`
	CheckedAt       time.Time `json:"checked_at"`
	FromCache       bool      `json:"from_cache"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	HTMLURL string        `json:"html_url"`
	Body    string        `json:"body"`
	Assets  []githubAsset `json:"assets"`
}

// Check returns the latest release status, reusing the 24h local cache unless
// forceRefresh is true.
func Check(ctx context.Context, forceRefresh bool) (*Info, error) {
	if !forceRefresh {
		if cached, ok := readCache(); ok && time.Since(cached.CheckedAt) < cacheTTL {
			cached.CurrentVersion = Version
			cached.UpdateAvailable = isNewer(cached.LatestVersion, Version)
			cached.FromCache = true
			return cached, nil
		}
	}

	rel, err := fetchLatestRelease(ctx)
	if err != nil {
		return nil, err
	}

	info := &Info{
		CurrentVersion:  Version,
		LatestVersion:   strings.TrimSpace(rel.TagName),
		UpdateAvailable: isNewer(rel.TagName, Version),
		ReleaseURL:      rel.HTMLURL,
		ReleaseNotes:    strings.TrimSpace(rel.Body),
		CheckedAt:       time.Now().UTC(),
		FromCache:       false,
	}

	if info.UpdateAvailable {
		populateDesktopAssets(info, rel)
	}

	_ = writeCache(info)
	return info, nil
}

func fetchLatestRelease(ctx context.Context) (*githubRelease, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", defaultRepo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build update request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgentHeader)

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to contact GitHub releases: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("no published releases found")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("failed to decode release response: %w", err)
	}
	return &rel, nil
}

// isNewer reports whether latest is strictly greater than current using major.minor.patch.
// Returns false if current is "dev" or either string cannot be parsed.
func isNewer(latest, current string) bool {
	if current == "" || current == "dev" {
		return false
	}
	l, okL := parseSemver(latest)
	c, okC := parseSemver(current)
	if !okL || !okC {
		return false
	}
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parseSemver(raw string) ([3]int, bool) {
	var out [3]int
	s := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	// Strip prerelease/build metadata if present (e.g. 0.1.1-beta.1).
	if idx := strings.IndexAny(s, "-+"); idx != -1 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func cachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lazycanvas", cacheFileName), nil
}

func readCache() (*Info, bool) {
	path, err := cachePath()
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, false
	}
	return &info, true
}

func writeCache(info *Info) error {
	path, err := cachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func populateDesktopAssets(info *Info, rel *githubRelease) {
	wantAsset, ok := expectedAssetName(TargetDesktop, rel.TagName)
	if !ok {
		return
	}

	for _, a := range rel.Assets {
		switch a.Name {
		case wantAsset:
			info.AssetName = a.Name
			info.AssetURL = a.BrowserDownloadURL
		case "SHA256SUMS":
			info.ChecksumURL = a.BrowserDownloadURL
		}
	}

	info.CanAutoUpdate = info.AssetURL != "" && info.ChecksumURL != ""
}
