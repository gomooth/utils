package valutil

import (
	crand "crypto/rand"
	"math"
	"math/big"
	"math/rand/v2"
)

// Rand 生成 [min, max) 范围内的随机数
// 注意：max <= min 时返回 min，不返回错误
// 对于 float 类型，NaN/Inf 输入返回零值
func Rand[T number](min, max T) T {
	switch any(min).(type) {
	case float32, float64:
		fmin, fmax := float64(min), float64(max)
		if math.IsNaN(fmin) || math.IsNaN(fmax) || math.IsInf(fmin, 0) || math.IsInf(fmax, 0) {
			var zero T
			return zero
		}
		if fmax <= fmin {
			return min
		}
		return T(rand.Float64()*(fmax-fmin) + fmin)
	default:
		if max <= min {
			return min
		}
		uDiff := uint64(max) - uint64(min)
		return T(rand.Uint64N(uDiff) + uint64(min))
	}
}

// SecureRand 生成 [min, max) 范围内的加密安全随机数
func SecureRand[T number](min, max T) (T, error) {
	if min > max {
		return 0, ErrInvalidRange
	}
	if max == min {
		return min, nil
	}
	switch any(min).(type) {
	case float32, float64:
		fmin, fmax := float64(min), float64(max)
		if math.IsNaN(fmin) || math.IsNaN(fmax) || math.IsInf(fmin, 0) || math.IsInf(fmax, 0) {
			return 0, ErrInvalidRange
		}
		t, err := secureRandFloat(fmin, fmax)
		return T(t), err
	default:
		return secureRandInt(min, max)
	}
}

// RandAlphanum 生成固定长度的随机字符串，n <= 0 时返回空字符串
func RandAlphanum(n int) string {
	if n <= 0 {
		return ""
	}
	const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.IntN(len(letterBytes))]
	}
	return string(b)
}

// RandSafeAlphanum 生成固定长度的随机易辨识的字符串
// 适合用于验证码、密码等需要人工识别的场景，n <= 0 时返回空字符串
func RandSafeAlphanum(n int) string {
	if n <= 0 {
		return ""
	}
	const letterBytes = "abcdefghijkmnpqrstuvwxyABCDEFGHJKLMNPQRSTUVWXY3456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.IntN(len(letterBytes))]
	}
	return string(b)
}

// secureRandInt 生成 [min, max) 范围内整数类型的安全随机数
func secureRandInt[T number](min, max T) (T, error) {
	uDiff := uint64(max) - uint64(min)
	bigDiff := new(big.Int).SetUint64(uDiff)
	n, err := crand.Int(crand.Reader, bigDiff)
	if err != nil {
		return 0, err
	}
	return T(n.Uint64() + uint64(min)), nil
}

// secureRandFloat 生成 [min, max) 范围内浮点数类型的安全随机数
func secureRandFloat(min, max float64) (float64, error) {
	// 生成 [0, 1<<53) 的大随机整数 (保证浮点数精度)
	bigN := new(big.Int).Lsh(big.NewInt(1), 53)
	n, err := crand.Int(crand.Reader, bigN)
	if err != nil {
		return 0, err
	}

	// 转换为 [0,1) 范围的浮点数
	f := float64(n.Int64()) / float64(1<<53)

	// 调整到 [min, max) 范围
	return min + f*(max-min), nil
}
