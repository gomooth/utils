package fsutil

import (
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var _tree = []string{
	"test/1.md",
	"test/2.md",
	"test/3.md",
	"test/a/1.md",
	"test/a/a/1.md",
	"test/a/a/2.md",
	"test/a/b/1.md",
	"test/a/c/1.md",
	"test/b/a/b/1.md",
	"test/test/a/b/1.md",
}

func _makeFileTree() {
	for _, s := range _tree {
		dir := path.Dir(s)
		if len(dir) > 0 {
			_ = os.MkdirAll(dir, fs.ModePerm)
		}

		if _, err := os.Create(s); nil != err {
			panic(err)
		}
	}
}

func _clear() {
	_ = os.RemoveAll("test")
	_ = os.RemoveAll("test2")
}

func TestExist(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/test.txt"
	_ = os.WriteFile(file, []byte("hello"), 0666)

	assert.True(t, Exist(file))
	assert.False(t, Exist(file+".no-exist"))
	assert.False(t, Exist(dir))
}

func TestPathExist(t *testing.T) {
	dir := t.TempDir()
	assert.True(t, PathExist(dir))
	assert.False(t, PathExist(dir+"/no-exist"))

	// 已有文件不应被判为目录
	file := dir + "/test.txt"
	_ = os.WriteFile(file, []byte("test"), 0666)
	assert.False(t, PathExist(file))
}

func TestIsDir(t *testing.T) {
	dir := t.TempDir()
	assert.True(t, IsDir(dir))
	assert.False(t, IsDir(dir+"/no-exist"))

	file := dir + "/test.txt"
	_ = os.WriteFile(file, []byte("test"), 0666)
	assert.False(t, IsDir(file))
}

func TestClear(t *testing.T) {
	_makeFileTree()

	err := Clear("test")
	assert.Nil(t, err)

	for _, s := range _tree {
		_, err := os.Stat(s)
		assert.True(t, os.IsNotExist(err))
	}
}

func TestCopy(t *testing.T) {
	_makeFileTree()

	total, err := Copy(_tree[0], "test2/copied/1")
	assert.Nil(t, err)
	info, err := os.Stat(_tree[0])
	assert.Nil(t, err)
	assert.Equal(t, total, info.Size())

	_, err = Copy(_tree[0], "test2/copied")
	assert.NotNil(t, err)

	_clear()
}

func TestCopyFile_Overwrite(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/src.txt"
	dst := dir + "/dst.txt"
	_ = os.WriteFile(src, []byte("hello"), 0666)
	_ = os.WriteFile(dst, []byte("old"), 0666)

	// overwrite=false 且目标已存在，应返回错误
	_, err := CopyFile(src, dst, false)
	assert.NotNil(t, err)

	// overwrite=true 且目标已存在，应成功覆盖
	_, err = CopyFile(src, dst, true)
	assert.Nil(t, err)

	data, _ := os.ReadFile(dst)
	assert.Equal(t, "hello", string(data))
}

func TestCopyFile_Permissions(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/src.txt"
	dst := dir + "/dst.txt"
	_ = os.WriteFile(src, []byte("hello"), 0755)

	_, err := CopyFile(src, dst, true)
	assert.Nil(t, err)

	srcInfo, _ := os.Stat(src)
	dstInfo, _ := os.Stat(dst)
	assert.Equal(t, srcInfo.Mode(), dstInfo.Mode())
}

func TestCopyPath(t *testing.T) {
	_makeFileTree()

	err := CopyPath("test", "test2")
	assert.Nil(t, err)

	assert.True(t, PathExist("test2"))
	for _, s := range _tree {
		assert.True(t, Exist(strings.Replace(s, "test", "test2", 1)))
	}

	_clear()
}

func TestCopyPath_SameDir(t *testing.T) {
	dir := t.TempDir()
	err := CopyPath(dir, dir)
	assert.NotNil(t, err)
}

func TestCopyPath_DstIsFile(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/src"
	dst := dir + "/dst"
	_ = os.MkdirAll(src, 0755)
	_ = os.WriteFile(dst, []byte("not a dir"), 0666)

	err := CopyPath(src, dst)
	assert.NotNil(t, err)
}
