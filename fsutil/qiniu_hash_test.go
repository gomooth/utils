package fsutil

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQiNiuHash_SmallFile(t *testing.T) {
	// <= 4MB: etag = 0x16 + SHA1(content)
	content := []byte("hello world")
	reader := bytes.NewReader(content)

	etag, err := QiNiuHash(reader, int64(len(content)))
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// 手动计算预期值
	h := sha1.New()
	h.Write(content)
	sha1Buf := append([]byte{0x16}, h.Sum(nil)...)
	expected := base64.RawURLEncoding.EncodeToString(sha1Buf)
	assert.Equal(t, expected, etag)
}

func TestQiNiuHash_EmptyContent(t *testing.T) {
	content := []byte{}
	reader := bytes.NewReader(content)

	etag, err := QiNiuHash(reader, 0)
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// 空内容: blockCount(0) = 0, 走 <= 1 分支
	h := sha1.New()
	sha1Buf := append([]byte{0x16}, h.Sum(nil)...)
	expected := base64.RawURLEncoding.EncodeToString(sha1Buf)
	assert.Equal(t, expected, etag)
}

func TestQiNiuHash_LargeFile(t *testing.T) {
	// > 4MB: etag = 0x96 + SHA1(SHA1(block1) + SHA1(block2) + ...)
	// 创建 4MB + 1 字节的内容，确保分两块
	blockSize := 1 << 22 // 4MB
	content := make([]byte, blockSize+1)
	for i := range content {
		content[i] = byte(i % 256)
	}

	reader := bytes.NewReader(content)
	etag, err := QiNiuHash(reader, int64(len(content)))
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// 手动验证
	// 第一块
	h1 := sha1.New()
	h1.Write(content[:blockSize])
	// 第二块（1 字节）
	h2 := sha1.New()
	h2.Write(content[blockSize:])

	sha1BlockBuf := append(h1.Sum(nil), h2.Sum(nil)...)
	hFinal := sha1.New()
	hFinal.Write(sha1BlockBuf)
	sha1Buf := append([]byte{0x96}, hFinal.Sum(nil)...)
	expected := base64.RawURLEncoding.EncodeToString(sha1Buf)
	assert.Equal(t, expected, etag)
}

func TestQiNiuHash_ExactlyOneBlock(t *testing.T) {
	// 恰好 4MB: blockCount = 1, 走 <= 1 分支
	blockSize := 1 << 22
	content := make([]byte, blockSize)
	for i := range content {
		content[i] = byte(i % 256)
	}

	reader := bytes.NewReader(content)
	etag, err := QiNiuHash(reader, int64(len(content)))
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// blockCount = 1, 走 0x16 分支
	h := sha1.New()
	h.Write(content)
	sha1Buf := append([]byte{0x16}, h.Sum(nil)...)
	expected := base64.RawURLEncoding.EncodeToString(sha1Buf)
	assert.Equal(t, expected, etag)
}

func TestQiNiuHash_MultipleBlocks(t *testing.T) {
	// 3 个块：恰好 12MB
	blockSize := 1 << 22
	content := make([]byte, blockSize*3)
	for i := range content {
		content[i] = byte(i % 256)
	}

	reader := bytes.NewReader(content)
	etag, err := QiNiuHash(reader, int64(len(content)))
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// 应以 0x96 开头
	decoded, err := base64.RawURLEncoding.DecodeString(etag)
	assert.NoError(t, err)
	assert.Equal(t, byte(0x96), decoded[0])
}

func TestQiNiuFileHash(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/test.txt"
	content := []byte("test content for qiniu hash")

	err := os.WriteFile(file, content, 0666)
	assert.NoError(t, err)

	etag, err := QiNiuFileHash(file)
	assert.NoError(t, err)
	assert.NotEmpty(t, etag)

	// 与 QiNiuHash 的结果对比
	reader := bytes.NewReader(content)
	expected, err := QiNiuHash(reader, int64(len(content)))
	assert.NoError(t, err)
	assert.Equal(t, expected, etag)
}

func TestQiNiuFileHash_NotExist(t *testing.T) {
	_, err := QiNiuFileHash("/nonexistent/file.txt")
	assert.Error(t, err)
}

func TestQiNiuFileHash_Directory(t *testing.T) {
	dir := t.TempDir()
	_, err := QiNiuFileHash(dir)
	assert.Error(t, err)
}

func TestBlockCount(t *testing.T) {
	tests := []struct {
		name     string
		fsize    int64
		expected int
	}{
		{"zero", 0, 0},
		{"negative", -1, 0},
		{"1 byte", 1, 1},
		{"4MB-1", 1<<22 - 1, 1},
		{"4MB exactly", 1 << 22, 1},
		{"4MB+1", 1<<22 + 1, 2},
		{"8MB", 1 << 23, 2},
		{"12MB", 3 << 22, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, blockCount(tt.fsize))
		})
	}
}
