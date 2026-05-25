package userutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSum(t *testing.T) {
	pwd, err := Sum("123456")
	assert.NoError(t, err)
	assert.True(t, Check("123456", pwd))
	assert.False(t, Check("2222", pwd))
}

func TestSum_Empty(t *testing.T) {
	_, err := Sum("")
	assert.Error(t, err)

	_, err = Sum("   ")
	assert.Error(t, err)
}

func TestCheck_Empty(t *testing.T) {
	pwd, _ := Sum("123456")
	assert.False(t, Check("", pwd))
	assert.False(t, Check("   ", pwd))
}

func TestSum_TooLong(t *testing.T) {
	longPwd := string(make([]byte, 73))
	for i := range longPwd {
		longPwd = longPwd[:i] + "a" + longPwd[i+1:]
	}
	_, err := Sum(longPwd)
	assert.ErrorIs(t, err, ErrPasswordTooLong)
}

func TestCheckWithError(t *testing.T) {
	pwd, err := Sum("123456")
	assert.NoError(t, err)

	// 匹配
	ok, err := CheckWithError("123456", pwd)
	assert.True(t, ok)
	assert.NoError(t, err)

	// 不匹配
	ok, err = CheckWithError("wrong", pwd)
	assert.False(t, ok)
	assert.NoError(t, err)

	// 空密码
	ok, err = CheckWithError("", pwd)
	assert.False(t, ok)
	assert.NoError(t, err)

	// 哈希格式损坏
	ok, err = CheckWithError("123456", "invalid-hash")
	assert.False(t, ok)
	assert.Error(t, err)
}
