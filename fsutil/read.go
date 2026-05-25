package fsutil

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"
)

// Read2Base64 读文件并返回内容的 `base64` 编码。
// 一般用在图片处理时。
// 大文件建议使用 Read2Base64Writer 以避免 OOM。
func Read2Base64(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	fi, err := f.Stat()
	if err != nil {
		return "", err
	}
	if fi.IsDir() {
		return "", fmt.Errorf("path is a directory, not a file: %s", path)
	}

	// 防止 base64 编码后长度溢出 int 导致 panic
	// EncodedLen(n) = (n+2)/3*4，需要 (n+2)/3*4 <= maxInt
	// 即 n <= maxInt/4*3 - 2
	const maxInt = int64(^uint(0) >> 1)
	const maxSafeSize int64 = maxInt/4*3 - 2
	if fi.Size() > maxSafeSize {
		return "", fmt.Errorf("file too large, use Read2Base64Writer instead")
	}

	var builder strings.Builder
	builder.Grow(base64.StdEncoding.EncodedLen(int(fi.Size())))

	enc := base64.NewEncoder(base64.StdEncoding, &builder)
	if _, err := io.Copy(enc, f); err != nil {
		_ = enc.Close()
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return builder.String(), nil
}

// Read2Base64Writer 读文件并将 base64 编码写入 dst，适用于大文件场景。
func Read2Base64Writer(dst io.Writer, path string) error {
	if dst == nil {
		return fmt.Errorf("dst writer is nil")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if fi.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}

	enc := base64.NewEncoder(base64.StdEncoding, dst)
	if _, err := io.Copy(enc, f); err != nil {
		_ = enc.Close()
		return err
	}
	return enc.Close()
}
