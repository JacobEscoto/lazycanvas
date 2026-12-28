package canvas

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const maxConcurrentTransfers = 4

// Module represents a Canvas LMS course module containing downloadable files.
type Module struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	Position int           `json:"position"`
	Files    []*ModuleFile `json:"files"`
}

// ModuleFile represents a file item inside a module with resolved download metadata.
type ModuleFile struct {
	ID           int64  `json:"id"`
	ModuleID     int64  `json:"module_id"`
	ModuleName   string `json:"module_name"`
	Title        string `json:"title"`
	DisplayName  string `json:"display_name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
	DonwloadURL  string `json:"download_url,omitempty"`
	Downloadable bool   `json:"downloadable"`
	Error        string `json:"error,omitempty"`
}

// DownloadProgress reports the state of a single file during a batch download.
type DownloadProgress struct {
	FileID   int64  `json:"file_id"`
	Filename string `json:"filename"`
	Status   string `json:"status"` // "downloading", "completed", "failed"
	Path     string `json:"path,omitempty"`
	Error    string `json:"error,omitempty"`
}

type rawModule struct {
	ID       int64           `json:"id"`
	Name     string          `json:"name"`
	Position int             `json:"position"`
	Items    []rawModuleItem `json:"items"`
}

type rawModuleItem struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	ContentID int64  `json:"content_id"`
}

type rawFile struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	URL         string `json:"url"`
}

// GetModules fetches course modules and resolves metadata for all File items.
func (c *Client) GetModules(ctx context.Context, courseID int64) ([]*Module, error) {
	query := url.Values{}
	query.Add("include[]", "items")
	query.Set("per_page", "50")

	endpoint := fmt.Sprintf("/courses/%d/modules", courseID)
	var rawModules []rawModule
	if err := c.doRequest(ctx, http.MethodGet, endpoint, query, &rawModules); err != nil {
		return nil, err
	}

	modules := make([]*Module, 0, len(rawModules))
	var filesToResolve []*ModuleFile

	for _, rm := range rawModules {
		mod := &Module{
			ID:       rm.ID,
			Name:     rm.Name,
			Position: rm.Position,
			Files:    make([]*ModuleFile, 0),
		}
		for _, item := range rm.Items {
			if item.Type != "File" || item.ContentID <= 0 {
				continue
			}
			mf := &ModuleFile{
				ID:          item.ContentID,
				ModuleID:    rm.ID,
				ModuleName:  rm.Name,
				Title:       item.Title,
				DisplayName: item.Title,
			}
			mod.Files = append(mod.Files, mf)
			filesToResolve = append(filesToResolve, mf)
		}
		modules = append(modules, mod)
	}
	c.resolveModuleFiles(ctx, courseID, filesToResolve)
	return modules, nil
}

// GetFileByID fetches metadata and signed download URL for a single course file.
func (c *Client) GetFileByID(ctx context.Context, courseID, fileID int64) (*rawFile, error) {
	endpoint := fmt.Sprintf("/courses/%d/files/%d", courseID, fileID)
	var f rawFile
	if err := c.doRequest(ctx, http.MethodGet, endpoint, nil, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (c *Client) resolveModuleFiles(ctx context.Context, courseID int64, files []*ModuleFile) {
	sem := make(chan struct{}, maxConcurrentTransfers)
	var wg sync.WaitGroup

	for _, f := range files {
		wg.Add(1)
		go func(mf *ModuleFile) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				mf.Error = ctx.Err().Error()
				return
			}

			rf, err := c.GetFileByID(ctx, courseID, mf.ID)
			if err != nil {
				mf.Error = err.Error()
				return
			}
			if rf.DisplayName != "" {
				mf.DisplayName = rf.DisplayName
			}
			mf.Size = rf.Size
			mf.ContentType = rf.ContentType
			mf.DonwloadURL = rf.URL
			mf.Downloadable = rf.URL != ""
		}(f)
	}

	wg.Wait()
}

// DownloadFiles downloads the selected module files concurrently to targetDir.
func (c *Client) DownloadFiles(
	ctx context.Context, files []*ModuleFile, targetDir string,
	organizeByModule bool, onProgress func(DownloadProgress),
) []DownloadProgress {
	results := make([]DownloadProgress, len(files))
	sem := make(chan struct{}, maxConcurrentTransfers)
	var wg sync.WaitGroup

	emit := func(p DownloadProgress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	for i, f := range files {
		wg.Add(1)
		go func(idx int, mf *ModuleFile) {
			defer wg.Done()

			name := sanitizeFilename(mf.DisplayName)
			if name == "" {
				name = fmt.Sprintf("file_%d", mf.ID)
			}

			if mf == nil || !mf.Downloadable || mf.DonwloadURL == "" {
				res := DownloadProgress{
					FileID:   mf.ID,
					Filename: name,
					Status:   "failed",
					Error:    "file is not downloadable or missing URL",
				}
				results[idx] = res
				emit(res)
				return
			}

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				res := DownloadProgress{
					FileID:   mf.ID,
					Filename: name,
					Status:   "failed",
					Error:    ctx.Err().Error(),
				}
				results[idx] = res
				emit(res)
				return
			}

			emit(DownloadProgress{
				FileID:   mf.ID,
				Filename: name,
				Status:   "downloading",
			})

			dir := targetDir
			if organizeByModule && mf.ModuleName != "" {
				dir = filepath.Join(targetDir, sanitizeFilename(mf.ModuleName))
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				res := DownloadProgress{
					FileID:   mf.ID,
					Filename: name,
					Status:   "failed",
					Error:    err.Error(),
				}
				results[idx] = res
				emit(res)
				return
			}

			destPath := filepath.Join(dir, name)
			if err := c.downloadToPath(ctx, mf.DonwloadURL, destPath); err != nil {
				res := DownloadProgress{
					FileID:   mf.ID,
					Filename: name,
					Status:   "failed",
					Error:    err.Error(),
				}
				results[idx] = res
				emit(res)
				return
			}

			res := DownloadProgress{
				FileID:   mf.ID,
				Filename: name,
				Status:   "completed",
				Path:     destPath,
			}
			results[idx] = res
			emit(res)
		}(i, f)
	}

	wg.Wait()
	return results
}

func (c *Client) downloadToPath(ctx context.Context, rawURL, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return newAPIError(resp.StatusCode, rawURL, "failed to download file")
	}

	tmpPath := destPath + ".part"
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, resp.Body); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	return os.Rename(tmpPath, destPath)
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "-",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	clean := strings.TrimSpace(replacer.Replace(name))
	clean = strings.Trim(clean, ".")
	return clean
}
