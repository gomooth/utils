package fsutil

import (
	"bytes"
	"encoding/base64"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRead2Base64(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/test.txt"
	content := []byte("hello world")
	_ = os.WriteFile(file, content, 0666)

	encoded, err := Read2Base64(file)
	assert.NoError(t, err)

	expected := base64.StdEncoding.EncodeToString(content)
	assert.Equal(t, expected, encoded)
}

func TestRead2Base64_LargeFile(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/large.bin"
	content := make([]byte, 1024*1024) // 1MB
	for i := range content {
		content[i] = byte(i % 256)
	}
	_ = os.WriteFile(file, content, 0666)

	encoded, err := Read2Base64(file)
	assert.NoError(t, err)

	expected := base64.StdEncoding.EncodeToString(content)
	assert.Equal(t, expected, encoded)
}

func TestRead2Base64Writer(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/test.txt"
	content := []byte("hello world")
	_ = os.WriteFile(file, content, 0666)

	var buf bytes.Buffer
	err := Read2Base64Writer(&buf, file)
	assert.NoError(t, err)

	expected := base64.StdEncoding.EncodeToString(content)
	assert.Equal(t, expected, buf.String())
}

func TestRead2Base64_Directory(t *testing.T) {
	dir := t.TempDir()
	_, err := Read2Base64(dir)
	assert.Error(t, err)
}
