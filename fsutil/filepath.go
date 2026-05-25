package fsutil

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Exist 判断文件是否存在
func Exist(filename string) bool {
	info, err := os.Stat(filename)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// IsDir 判断所给路径是否为文件夹
func IsDir(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

// PathExist 判断路径/目录是否存在
func PathExist(path string) bool {
	info, _ := os.Stat(path)
	return info != nil && info.IsDir()
}

// clearOption 清理选项
type clearOption struct {
	followSymlink bool
}

// ClearOptionFunc 清理选项函数
type ClearOptionFunc func(*clearOption)

// WithFollowSymlink 设置跟随符号链接，默认不跟随（只操作链接本身）
func WithFollowSymlink() ClearOptionFunc {
	return func(o *clearOption) {
		o.followSymlink = true
	}
}

// Clear 清理路径：若为文件则删除文件，若为目录则删除目录下所有内容但保留目录本身
// 默认不跟随符号链接，遇到符号链接时只删除链接本身
func Clear(filePath string, opts ...ClearOptionFunc) error {
	var opt clearOption
	for _, o := range opts {
		o(&opt)
	}

	return clear0(filePath, &opt)
}

func clear0(filePath string, opt *clearOption) error {
	info, err := os.Lstat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	// 处理符号链接
	if info.Mode()&os.ModeSymlink != 0 {
		if !opt.followSymlink {
			// 不跟随，只删除链接本身
			return os.Remove(filePath)
		}
		// 跟随符号链接，获取目标信息
		targetInfo, err := os.Stat(filePath)
		if err != nil {
			// 目标不存在，只删除链接本身
			return os.Remove(filePath)
		}
		info = targetInfo
	}

	if info.IsDir() {
		entries, err := os.ReadDir(filePath)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := clear0(filepath.Join(filePath, entry.Name()), opt); err != nil {
				return err
			}
		}
		return nil
	}

	return os.Remove(filePath)
}

// Copy 复制文件
func Copy(src, dst string) (int64, error) {
	return CopyFile(src, dst, true)
}

// CopyFile 复制文件
func CopyFile(src, dst string, overwrite bool) (int64, error) {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return 0, err
	}

	if !sourceFileStat.Mode().IsRegular() || sourceFileStat.IsDir() {
		return 0, fmt.Errorf("`%s` is not a regular file", src)
	}

	// 检查 src 和 dst 是否指向同一文件
	if dstStat, err := os.Stat(dst); err == nil {
		if os.SameFile(sourceFileStat, dstStat) {
			return 0, fmt.Errorf("`%s` and `%s` refer to the same file", src, dst)
		}
	}

	source, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = source.Close()
	}()

	// 如果目标目录不存在，则创建
	dstDir := filepath.Dir(dst)
	if !PathExist(dstDir) {
		srcDirStat, err := os.Stat(filepath.Dir(src))
		if err != nil {
			if err := os.MkdirAll(dstDir, 0755); err != nil {
				return 0, fmt.Errorf("failed to create destination directory %s: %w", dstDir, err)
			}
		} else {
			if !srcDirStat.IsDir() {
				return 0, fmt.Errorf("`%s` file dir stat error", src)
			}
			if err := os.MkdirAll(dstDir, srcDirStat.Mode()); err != nil {
				return 0, fmt.Errorf("failed to create destination directory %s: %w", dstDir, err)
			}
		}
	}

	if !overwrite {
		// overwrite=false 时使用 O_EXCL 原子创建，避免 TOCTOU 竞态
		destination, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, sourceFileStat.Mode())
		if err != nil {
			if os.IsExist(err) {
				return 0, fmt.Errorf("`%s` already exists", dst)
			}
			return 0, err
		}

		n, copyErr := io.Copy(destination, source)
		closeErr := destination.Close()
		if copyErr != nil {
			_ = os.Remove(dst)
			return n, copyErr
		}
		if closeErr != nil {
			_ = os.Remove(dst)
			return n, closeErr
		}

		if err := os.Chmod(dst, sourceFileStat.Mode()); err != nil {
			return n, err
		}
		return n, nil
	}

	// overwrite=true 时写入临时文件，成功后原子替换，避免覆盖失败时丢失已有文件
	tmpFile, err := os.CreateTemp(dstDir, ".copy-*")
	if err != nil {
		return 0, fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	n, copyErr := io.Copy(tmpFile, source)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return n, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return n, closeErr
	}

	if err := os.Chmod(tmpPath, sourceFileStat.Mode()); err != nil {
		_ = os.Remove(tmpPath)
		return n, err
	}

	if err := os.Rename(tmpPath, dst); err != nil {
		_ = os.Remove(tmpPath)
		return n, fmt.Errorf("failed to rename temp file: %w", err)
	}

	return n, nil
}

// CopyPath 拷贝目录
func CopyPath(src, dst string) error {
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)

	if src == "" || dst == "" {
		return fmt.Errorf("src and dst must not be empty")
	}
	if info, err := os.Stat(src); os.IsNotExist(err) || !info.IsDir() {
		return fmt.Errorf("`src` not dir")
	}

	// 检查 dst 不是已存在的文件
	if info, err := os.Stat(dst); err == nil && !info.IsDir() {
		return fmt.Errorf("`dst` already exists as a file: %s", dst)
	}

	// 检查 dst 不是 src 的子目录，防止递归复制
	// 使用 EvalSymlinks 解析符号链接，防止 src 为符号链接时绕过检查
	absSrc, err := filepath.Abs(src)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path of src: %w", err)
	}
	absDst, err := filepath.Abs(dst)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path of dst: %w", err)
	}
	if resolvedSrc, err := filepath.EvalSymlinks(absSrc); err == nil {
		absSrc = resolvedSrc
	}
	if resolvedDst, err := filepath.EvalSymlinks(absDst); err == nil {
		absDst = resolvedDst
	}
	if absSrc == absDst {
		return fmt.Errorf("src and dst refer to the same directory")
	}
	if strings.HasPrefix(absDst, absSrc+string(os.PathSeparator)) {
		return fmt.Errorf("dst must not be a subdirectory of src")
	}

	// 记录 dst 目录是否由本次操作创建，失败时用于清理
	dstExisted := false
	if info, err := os.Stat(dst); err != nil && os.IsNotExist(err) {
		dstExisted = false
	} else if err == nil && info.IsDir() {
		dstExisted = true
	}

	walkErr := filepath.Walk(src, func(filename string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relationPath := strings.TrimPrefix(filename, src)
		relationPath = strings.TrimPrefix(relationPath, string(os.PathSeparator))
		dstFilename := filepath.Join(dst, relationPath)

		if info.IsDir() {
			if err := os.MkdirAll(dstFilename, info.Mode()); err != nil {
				return err
			}
			return os.Chmod(dstFilename, info.Mode())
		}

		_, err = Copy(filename, dstFilename)
		return err
	})

	if walkErr != nil {
		// 失败时清理已复制的部分
		if !dstExisted {
			_ = os.RemoveAll(dst)
		} else {
			_ = Clear(dst)
		}
		return walkErr
	}

	return nil
}
