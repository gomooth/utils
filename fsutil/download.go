package fsutil

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const defaultDownloadTimeout = 30 * time.Second

// Download 下载远程文件，默认超时 30 秒，仅支持 http/https 协议
func Download(filename, remoteUrl string) error {
	return DownloadWithTimeout(filename, remoteUrl, defaultDownloadTimeout)
}

// DownloadWithTimeout 下载远程文件，支持自定义超时
func DownloadWithTimeout(filename, remoteUrl string, timeout time.Duration) error {
	u, err := url.Parse(remoteUrl)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported protocol: %s", u.Scheme)
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			if len(via) > 0 && via[0].URL.Scheme == "https" && req.URL.Scheme == "http" {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
	resp, err := client.Get(remoteUrl)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// 排空 body 以允许连接复用
		_, _ = io.Copy(io.Discard, resp.Body)
		if resp.StatusCode == 301 || resp.StatusCode == 302 {
			if loc := resp.Header.Get("Location"); loc != "" {
				if u, _ := url.Parse(loc); u != nil && u.Scheme == "http" && remoteUrl != "" {
					if orig, _ := url.Parse(remoteUrl); orig != nil && orig.Scheme == "https" {
						return fmt.Errorf("insecure redirect: https to http is not allowed")
					}
				}
			}
		}
		return fmt.Errorf("remote response failed, status code = %d", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(filename), fs.ModePerm); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 写入临时文件，成功后再原子替换，避免下载失败时丢失已有文件
	tmpFile, err := os.CreateTemp(filepath.Dir(filename), ".download-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	_, copyErr := io.Copy(tmpFile, resp.Body)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}

	if err := os.Rename(tmpPath, filename); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}
	return nil
}
