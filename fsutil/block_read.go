package fsutil

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// BlockRead 分块读取大文件，每次最多读取 4KB 内容
// 注意：handle 接收的 []byte 在下次迭代时会被复用，不要保存该切片的引用。
// 如需保留数据，请在 handle 内复制。
func BlockRead(fileName string, handle func([]byte) error) error {
	if handle == nil {
		return errors.New("handle is nil")
	}
	f, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("can't open file: %s: %w", fileName, err)
	}
	defer func() {
		_ = f.Close()
	}()

	buf := make([]byte, 4096)
	for {
		nr, err := f.Read(buf[:])
		if nr > 0 {
			if err := handle(buf[:nr]); err != nil {
				return fmt.Errorf("handle failed: %w", err)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("error reading file: %s: %w", fileName, err)
		}
	}
}
