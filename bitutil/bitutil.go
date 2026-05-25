package bitutil

import "unsafe"

// unsignedBitCheckable 约束所有无符号整数类型
type unsignedBitCheckable interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// HasBitAt 检查无符号整数中从右数第pos位是否为1(pos 0-based)
// pos 从0开始计数，0表示最后一位；超出类型位宽返回 false
func HasBitAt[T unsignedBitCheckable](n T, pos uint) bool {
	bits := uint(unsafe.Sizeof(n)) * 8
	if pos >= bits {
		return false
	}
	return uint64(n)&(1<<pos) != 0
}

// SetBit 将无符号整数中从右数第pos位设置为1(pos 0-based)
// 超出类型位宽返回原值
func SetBit[T unsignedBitCheckable](n T, pos uint) T {
	bits := uint(unsafe.Sizeof(n)) * 8
	if pos >= bits {
		return n
	}
	return T(uint64(n) | (1 << pos))
}

// ClearBit 将无符号整数中从右数第pos位设置为0(pos 0-based)
// 超出类型位宽返回原值
func ClearBit[T unsignedBitCheckable](n T, pos uint) T {
	bits := uint(unsafe.Sizeof(n)) * 8
	if pos >= bits {
		return n
	}
	return T(uint64(n) & ^(1 << pos))
}

// ToggleBit 将无符号整数中从右数第pos位取反(pos 0-based)
// 超出类型位宽返回原值
func ToggleBit[T unsignedBitCheckable](n T, pos uint) T {
	bits := uint(unsafe.Sizeof(n)) * 8
	if pos >= bits {
		return n
	}
	return T(uint64(n) ^ (1 << pos))
}
