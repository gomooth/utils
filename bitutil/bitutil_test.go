package bitutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHasBitAt(t *testing.T) {
	a := byte(0b0000_0100)
	assert.True(t, HasBitAt(a, 2))
	assert.False(t, HasBitAt(a, 0))

	b := uint8(0b0000_0100)
	assert.True(t, HasBitAt(b, 2))
	assert.False(t, HasBitAt(b, 0))

	c := uint32(0b1000_0100)
	assert.True(t, HasBitAt(c, 2))
	assert.True(t, HasBitAt(c, 7))
	assert.False(t, HasBitAt(c, 0))

	d := uint64(0b0100_0000)
	assert.True(t, HasBitAt(d, 6))
	assert.False(t, HasBitAt(d, 0))
}

func TestHasBitAt_OutOfRange(t *testing.T) {
	assert.False(t, HasBitAt(uint8(0xFF), 8))
	assert.False(t, HasBitAt(uint8(0xFF), 100))
	assert.False(t, HasBitAt(uint16(0xFFFF), 16))
	assert.False(t, HasBitAt(uint32(0xFFFFFFFF), 32))
	assert.False(t, HasBitAt(uint64(0), 64))
	assert.False(t, HasBitAt(uint(0xFF), 100))
	assert.False(t, HasBitAt(uintptr(0xFF), 100))
}

func TestHasBitAt_Zero(t *testing.T) {
	assert.False(t, HasBitAt(uint8(0), 0))
	assert.False(t, HasBitAt(uint64(0), 0))
	assert.False(t, HasBitAt(uint64(0), 63))
}

func TestSetBit(t *testing.T) {
	assert.Equal(t, uint8(0b0000_0001), SetBit(uint8(0), 0))
	assert.Equal(t, uint8(0b0000_0010), SetBit(uint8(0), 1))
	assert.Equal(t, uint8(0b0000_0101), SetBit(uint8(0b0000_0100), 0))
	// 已设置的位不变
	assert.Equal(t, uint8(0b0000_0001), SetBit(uint8(0b0000_0001), 0))
	// 超出位宽返回原值
	assert.Equal(t, uint8(0xFF), SetBit(uint8(0xFF), 8))
}

func TestClearBit(t *testing.T) {
	assert.Equal(t, uint8(0b0000_0000), ClearBit(uint8(0b0000_0001), 0))
	assert.Equal(t, uint8(0b0000_0100), ClearBit(uint8(0b0000_0101), 0))
	// 已清除的位不变
	assert.Equal(t, uint8(0b0000_0000), ClearBit(uint8(0b0000_0000), 0))
	// 超出位宽返回原值
	assert.Equal(t, uint8(0xFF), ClearBit(uint8(0xFF), 8))
}

func TestToggleBit(t *testing.T) {
	// 0 → 1
	assert.Equal(t, uint8(0b0000_0001), ToggleBit(uint8(0), 0))
	// 1 → 0
	assert.Equal(t, uint8(0b0000_0000), ToggleBit(uint8(0b0000_0001), 0))
	// 部分切换
	assert.Equal(t, uint8(0b0000_0110), ToggleBit(uint8(0b0000_0100), 1))
	// 超出位宽返回原值
	assert.Equal(t, uint8(0xFF), ToggleBit(uint8(0xFF), 8))
}
