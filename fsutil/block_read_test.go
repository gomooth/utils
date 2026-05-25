package fsutil

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlockRead(t *testing.T) {
	// 创建临时测试文件（100KB）
	content := make([]byte, 1024*100)
	for i := range content {
		content[i] = byte(i % 256)
	}

	srcDir := t.TempDir()
	srcFile := srcDir + "/source.bin"
	err := os.WriteFile(srcFile, content, 0666)
	assert.Nil(t, err)

	// 读取并写入目标文件
	dstFile := srcDir + "/dest.bin"
	fd, err := os.OpenFile(dstFile, os.O_WRONLY|os.O_CREATE, 0666)
	assert.Nil(t, err)
	defer func() {
		_ = fd.Close()
	}()

	err = BlockRead(srcFile, func(data []byte) error {
		_, err := fd.Write(data)
		return err
	})
	assert.Nil(t, err)

	// 比较文件内容
	dst, err := os.ReadFile(dstFile)
	assert.Nil(t, err)
	assert.Equal(t, content, dst)
}

func TestBlockRead_NotExist(t *testing.T) {
	err := BlockRead("/nonexistent/file.bin", func(data []byte) error {
		return nil
	})
	assert.NotNil(t, err)
}

func TestBlockRead_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	emptyFile := dir + "/empty.bin"
	err := os.WriteFile(emptyFile, []byte{}, 0666)
	assert.Nil(t, err)

	called := false
	err = BlockRead(emptyFile, func(data []byte) error {
		called = true
		return nil
	})
	assert.Nil(t, err)
	assert.False(t, called, "handle should not be called for empty file")
}

func TestBlockRead_HandleError(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/test.bin"
	err := os.WriteFile(file, []byte("hello"), 0666)
	assert.Nil(t, err)

	expectedErr := errors.New("custom error")
	err = BlockRead(file, func(data []byte) error {
		return expectedErr
	})
	assert.ErrorIs(t, err, expectedErr)
}
