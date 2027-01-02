package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	checksumAssetName = "SHA256SUMS"
	downloadTimeout   = 2 * time.Minute
)

type TargetKind string

const (
	TargetCLI     TargetKind = "cli"
	TargetDesktop TargetKind = "desktop"
)

type ApplyResult struct {
	PreviousVersion   string `json:"previous_version"`
	NewVersion        string `json:"new_version"`
	TargetPath        string `json:"target_path"`
	RestartRequired   bool   `json:"restart_required"`
	InstallerLaunched bool   `json:"installer_launched"`
}

type ProgressFunc func(downloaded, size int64)

func expectedAssetName(kind TargetKind, version string) (string, bool) {
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	switch kind {
	case TargetCLI:
		switch runtime.GOOS + "/" + runtime.GOARCH {
		case "linux/amd64":
			return "lzc-linux.tar.gz", true
		case "windows/amd64":
			return "lzc-windows.zip", true
		case "darwin/arm64":
			return "lzc-macos-arm64.tar.gz", true
		case "darwin/amd64":
			return "lzc-macos-amd64.tar.gz", true
		default:
			return "", false
		}
	case TargetDesktop:
		if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" && os.Getenv("APPIMAGE") != "" {
			return fmt.Sprintf("lazycanvas-%s-linux-x86_64.AppImage", v), true
		}
		if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
			return fmt.Sprintf("lazycanvas-%s-windows-amd64-installer.exe", v), true
		}
		return "", false
	default:
		return "", false
	}
}

func resolveAssets(rel *githubRelease, kind TargetKind) (asset *githubAsset, checksumURL string, ok bool) {
	wanted, supported := expectedAssetName(kind, rel.TagName)
	if !supported {
		return nil, "", false
	}
	for i := range rel.Assets {
		a := &rel.Assets[i]
		if a.Name == wanted {
			asset = a
		}
		if a.Name == checksumAssetName {
			checksumURL = a.BrowserDownloadURL
		}
	}
	if asset == nil || checksumURL == "" {
		return nil, "", false
	}
	return asset, checksumURL, true
}

func resolveTargetPath(kind TargetKind) (string, error) {
	if kind == TargetDesktop {
		if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
			return "", nil
		}
		if appImage := os.Getenv("APPIMAGE"); appImage != "" {
			return appImage, nil
		}
		return "", errors.New("desktop auto-update is only supported for Linux AppImage and Windows installer builds")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to resolve executable path: %w", err)
	}
	return filepath.EvalSymlinks(exe)
}

func fetchExpectedSHA256(ctx context.Context, checksumURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", userAgentHeader)

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download %s: %w", checksumAssetName, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s returned status %d", checksumAssetName, resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if name == assetName {
			return hash, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("checksum for %s not found in %s", assetName, checksumAssetName)
}

func Apply(ctx context.Context, kind TargetKind, onProgress ProgressFunc) (*ApplyResult, error) {
	if Version == "" || Version == "dev" {
		return nil, errors.New("cannot auto-update a dev build")
	}

	targetPath, err := resolveTargetPath(kind)
	if err != nil {
		return nil, err
	}

	rel, err := fetchLatestRelease(ctx)
	if err != nil {
		return nil, err
	}
	if !isNewer(rel.TagName, Version) {
		return nil, fmt.Errorf("already up to date (%s)", Version)
	}

	asset, checksumURL, ok := resolveAssets(rel, kind)
	if !ok {
		return nil, fmt.Errorf("no auto-update asset available for %s/%s (%s)", runtime.GOOS, runtime.GOARCH, kind)
	}

	expectedHash, err := fetchExpectedSHA256(ctx, checksumURL, asset.Name)
	if err != nil {
		return nil, err
	}

	targetDir := filepath.Dir(targetPath)

	if kind == TargetDesktop && runtime.GOOS == "windows" {
		installerPath, err := downloadWindowsInstaller(ctx, asset.BrowserDownloadURL, expectedHash, asset.Name, onProgress)
		if err != nil {
			return nil, err
		}

		cmd := exec.Command(installerPath, "/S")
		if err := cmd.Start(); err != nil {
			_ = os.Remove(installerPath)
			return nil, fmt.Errorf("failed to launch installer: %w", err)
		}
		_ = cmd.Process.Release()

		if p, err := cachePath(); err == nil {
			_ = os.Remove(p)
		}
		return &ApplyResult{
			PreviousVersion:   Version,
			NewVersion:        strings.TrimSpace(rel.TagName),
			TargetPath:        installerPath,
			RestartRequired:   false,
			InstallerLaunched: true,
		}, nil
	}
	downloadTmp, err := os.CreateTemp(targetDir, ".lazycanvas-dl-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file in %s: %w", targetDir, err)
	}
	downloadPath := downloadTmp.Name()
	defer func() { _ = os.Remove(downloadPath) }()

	actualHash, err := downloadWithSHA256(ctx, asset.BrowserDownloadURL, downloadTmp, onProgress)
	_ = downloadTmp.Close()
	if err != nil {
		return nil, err
	}
	if actualHash != expectedHash {
		return nil, fmt.Errorf("checksum mismatch for %s (got %s, want %s)", asset.Name, actualHash, expectedHash)
	}

	replacePath := downloadPath
	if kind == TargetCLI {
		binName := "lzc"
		if runtime.GOOS == "windows" {
			binName = "lzc.exe"
		}
		extracted, err := extractCLIBinary(downloadPath, targetDir, asset.Name, binName)
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.Remove(extracted) }()
		replacePath = extracted
	}

	if err := os.Chmod(replacePath, 0o755); err != nil {
		return nil, fmt.Errorf("failed to set executable permissions: %w", err)
	}
	if err := os.Rename(replacePath, targetPath); err != nil {
		return nil, fmt.Errorf("failed to replace %s: %w", targetPath, err)
	}

	if p, err := cachePath(); err == nil {
		_ = os.Remove(p)
	}

	return &ApplyResult{
		PreviousVersion: Version,
		NewVersion:      strings.TrimSpace(rel.TagName),
		TargetPath:      targetPath,
		RestartRequired: kind == TargetDesktop,
	}, nil
}

func downloadWithSHA256(ctx context.Context, url string, dst io.Writer, onProgress ProgressFunc) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgentHeader)

	client := &http.Client{Timeout: downloadTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download update: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	hasher := sha256.New()
	var r io.Reader = resp.Body
	if onProgress != nil {
		r = &progressReader{r: resp.Body, total: resp.ContentLength, fn: onProgress}
	}
	if _, err := io.Copy(io.MultiWriter(dst, hasher), r); err != nil {
		return "", fmt.Errorf("failed while downloading update: %w", err)
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

type progressReader struct {
	r     io.Reader
	read  int64
	total int64
	fn    ProgressFunc
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.read += int64(n)
		p.fn(p.read, p.total)
	}
	return n, err
}

func extractCLIBinary(archivePath, targetDir, assetName, binName string) (string, error) {
	tmp, err := os.CreateTemp(targetDir, ".lzc-new-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if strings.HasSuffix(assetName, ".zip") {
		zr, err := zip.OpenReader(archivePath)
		if err != nil {
			cleanup()
			return "", err
		}
		defer func() { _ = zr.Close() }()
		for _, f := range zr.File {
			if filepath.Base(f.Name) != binName {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				cleanup()
				return "", err
			}

			_, copyErr := io.Copy(tmp, rc)
			_ = rc.Close()
			if copyErr != nil {
				cleanup()
				return "", copyErr
			}
			return tmpPath, tmp.Close()
		}
		cleanup()
		return "", fmt.Errorf("%s not found in %s", binName, assetName)
	}

	f, err := os.Open(archivePath)
	if err != nil {
		cleanup()
		return "", err
	}
	defer func() { _ = f.Close() }()
	gzr, err := gzip.NewReader(f)
	if err != nil {
		cleanup()
		return "", err
	}
	defer func() { _ = gzr.Close() }()
	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			cleanup()
			return "", err
		}
		if filepath.Base(hdr.Name) == binName {
			if _, err := io.Copy(tmp, tr); err != nil {
				cleanup()
				return "", err
			}
			return tmpPath, tmp.Close()
		}
	}
	cleanup()
	return "", fmt.Errorf("%s not found in %s", binName, assetName)
}

func downloadWindowsInstaller(
	ctx context.Context,
	url, expectedHash, assetName string,
	onProgress ProgressFunc,
) (string, error) {
	tmp, err := os.CreateTemp("", "lazycanvas-update-*.exe")
	if err != nil {
		return "", fmt.Errorf("failed to create temp installer: %w", err)
	}
	installerPath := tmp.Name()

	actualHash, err := downloadWithSHA256(ctx, url, tmp, onProgress)
	_ = tmp.Close()
	if err != nil {
		_ = os.Remove(installerPath)
		return "", err
	}
	if actualHash != expectedHash {
		_ = os.Remove(installerPath)
		return "", fmt.Errorf("checksum mismatch for %s (got %s, want %s)", assetName, actualHash, expectedHash)
	}
	return installerPath, nil
}
