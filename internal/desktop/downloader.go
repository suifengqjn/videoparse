package desktop

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"videoparse/parse"
)

type DownloadProgress struct {
	File     int
	Count    int
	Received int64
	Total    int64
}

type Downloader struct {
	mu       sync.Mutex
	result   *parse.Result
	progress DownloadProgress
	settings Settings
}

func (d *Downloader) Resolve(input string) parse.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	result := parse.Parse(ctx, input, parse.Options{})
	if result.Data != nil && len(mediaFiles(result.Data)) == 0 {
		result = parse.Response{Code: 404, Msg: "没有找到可下载的媒体"}
	}
	d.mu.Lock()
	d.result = result.Data
	d.mu.Unlock()
	return result
}

func (d *Downloader) Progress() DownloadProgress {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.progress
}

func (d *Downloader) Download() (string, error) {
	destination := d.GetSettings().Directory
	d.mu.Lock()
	if d.progress.Count != 0 || d.result == nil {
		d.mu.Unlock()
		return "", fmt.Errorf("请先解析作品，或等待当前下载完成")
	}
	files := mediaFiles(d.result)
	d.progress = DownloadProgress{Count: len(files)}
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		d.progress = DownloadProgress{}
		d.mu.Unlock()
	}()

	dir, err := os.MkdirTemp(destination, "短视频-")
	if err != nil {
		return "", fmt.Errorf("无法创建下载文件夹: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			_ = os.RemoveAll(dir)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	for i, link := range files {
		if err := d.save(ctx, dir, i+1, link); err != nil {
			return "", err
		}
	}
	finished = true
	return dir, nil
}

func mediaFiles(r *parse.Result) []string {
	var files []string
	seen := map[string]bool{}
	add := func(raw string) {
		u, err := url.Parse(raw)
		if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && !seen[raw] {
			seen[raw] = true
			files = append(files, raw)
		}
	}
	if r.URL != nil {
		add(*r.URL)
	}
	for _, image := range r.Images {
		add(image)
	}
	for _, live := range r.LivePhoto {
		add(live.Image)
		add(live.Video)
	}
	return files
}

func (d *Downloader) save(ctx context.Context, dir string, index int, link string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载第 %d 个文件失败，HTTP %d", index, resp.StatusCode)
	}
	kind, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if strings.HasPrefix(kind, "text/") || kind == "application/json" {
		return fmt.Errorf("第 %d 个链接没有返回媒体文件", index)
	}
	ext := filepath.Ext(resp.Request.URL.Path)
	switch kind {
	case "video/mp4":
		ext = ".mp4"
	case "video/webm":
		ext = ".webm"
	case "audio/mpeg":
		ext = ".mp3"
	case "audio/flac", "audio/x-flac":
		ext = ".flac"
	case "audio/mp4":
		ext = ".m4a"
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	case "image/gif":
		ext = ".gif"
	}
	switch strings.ToLower(ext) {
	case ".mp4", ".mov", ".webm", ".m4a", ".mp3", ".flac", ".jpg", ".jpeg", ".png", ".webp", ".gif", ".avif":
	default:
		ext = ".bin"
	}
	file, err := os.Create(filepath.Join(dir, fmt.Sprintf("%02d%s", index, ext)))
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.progress.File, d.progress.Total, d.progress.Received = index, resp.ContentLength, 0
	d.mu.Unlock()
	_, copyErr := io.Copy(file, io.TeeReader(resp.Body, progressWriter{d}))
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

type progressWriter struct{ downloader *Downloader }

func (w progressWriter) Write(p []byte) (int, error) {
	w.downloader.mu.Lock()
	w.downloader.progress.Received += int64(len(p))
	w.downloader.mu.Unlock()
	return len(p), nil
}
