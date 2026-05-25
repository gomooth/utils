package valutil

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInt(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected int
		wantErr  bool
	}{
		{"int", 42, 42, false},
		{"float64", 3.14, 3, false},
		{"float64", 3.56, 3, false},
		{"true bool", true, 1, false},
		{"false bool", false, 0, false},
		{"valid string", "123", 123, false},
		{"valid float string", "123.456", 123, false},
		{"bool string yes", "yes", 1, false},
		{"bool string no", "no", 0, false},
		{"invalid string", "abc", 0, true},
		{"unsupported type", []int{}, 0, true},
		{"uint64 overflow", uint64(math.MaxInt) + 1, 0, true},
		{"float string overflow", "1e308", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MustInt(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				zero := Int(tt.input)
				assert.Zero(t, zero)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestIntWith(t *testing.T) {
	// 成功转换返回转换值
	assert.Equal(t, 42, IntWith("42", 0))

	// 失败转换返回默认值
	assert.Equal(t, -1, IntWith("abc", -1))
	assert.Equal(t, 0, IntWith([]int{}, 0))
}

func TestInt_StrOverflow(t *testing.T) {
	// 字符串溢出应直接返回 ErrOverflow，而非通过 float 回退产生错误值
	if strconv.IntSize == 64 {
		_, err := MustInt("-9223372036854775809") // MinInt64-1
		assert.ErrorIs(t, err, ErrOverflow)

		_, err = MustInt("9223372036854775808") // MaxInt64+1
		assert.ErrorIs(t, err, ErrOverflow)
	} else {
		_, err := MustInt("-2147483649") // MinInt32-1
		assert.ErrorIs(t, err, ErrOverflow)

		_, err = MustInt("2147483648") // MaxInt32+1
		assert.ErrorIs(t, err, ErrOverflow)
	}
}

func TestInt_OverflowCheck(t *testing.T) {
	if strconv.IntSize == 32 {
		// 32-bit: int64 和 uint32 可以溢出 int
		_, err := MustInt(int64(math.MaxInt32) + 1)
		assert.Error(t, err)

		_, err = MustInt(int64(math.MinInt32) - 1)
		assert.Error(t, err)

		_, err = MustInt(uint32(math.MaxInt32) + 1)
		assert.Error(t, err)
	} else {
		// 64-bit: int64 和 uint32 不可能溢出 int
		v, err := MustInt(int64(math.MaxInt))
		assert.NoError(t, err)
		assert.Equal(t, math.MaxInt, v)

		v, err = MustInt(uint32(math.MaxUint32))
		assert.NoError(t, err)
		assert.Equal(t, int(math.MaxUint32), v)
	}
}
