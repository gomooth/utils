package valutil

import (
	"math"
	"strconv"
	"strings"
)

// isRangeError 判断是否为 strconv 的溢出错误
func isRangeError(err error) bool {
	if ne, ok := err.(*strconv.NumError); ok {
		return ne.Err == strconv.ErrRange
	}
	return false
}

// Int 将任意值转换为整型，失败则返回0
func Int[T any](value T) int {
	v, err := MustInt(value)
	if err != nil {
		return 0
	}
	return v
}

// IntWith 将任意值转换为整型，失败则返回 defaulted
func IntWith[T any](value T, defaulted int) int {
	v, err := MustInt(value)
	if err != nil {
		return defaulted
	}
	return v
}

// MustInt 将任意值转换为整型
// 如果输入值是 数字，则直接转换；
// 如果输入值是 boolean，则 true 转为 1；false 转为 0；
// 如果输入值是 string，则按字符串转换规则
// 否则抛出 ERROR
func MustInt[T any](value T) (int, error) {
	switch v := any(value).(type) {
	case int:
		return v, nil
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		if v > math.MaxInt || v < math.MinInt {
			return 0, ErrOverflow
		}
		return int(v), nil
	case uint:
		if uint64(v) > uint64(math.MaxInt) {
			return 0, ErrOverflow
		}
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		if uint64(v) > uint64(math.MaxInt) {
			return 0, ErrOverflow
		}
		return int(v), nil
	case uint64:
		if v > uint64(math.MaxInt) {
			return 0, ErrOverflow
		}
		return int(v), nil
	case uintptr:
		if uint64(v) > uint64(math.MaxInt) {
			return 0, ErrOverflow
		}
		return int(v), nil
	case float32:
		return float2int(float64(v))
	case float64:
		return float2int(v)
	case string:
		return str2int(v)
	case bool:
		if v {
			return 1, nil
		}
		return 0, nil
	default:
		return 0, ErrUnsupportedType
	}
}

// float2int 将浮点数安全转换为整型，处理溢出和 NaN
func float2int(f float64) (int, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, ErrInvalidIntString
	}
	if f >= float64(math.MaxInt+1) || f < float64(math.MinInt) {
		return 0, ErrOverflow
	}
	return int(f), nil
}

// str2int 将字符串转换为整型
// 支持十进制、十六进制（0x/0X 前缀）和八进制（0o/0O 前缀）格式
func str2int(s string) (int, error) {
	s = strings.TrimSpace(s)

	// 检查是否为十六进制或八进制前缀
	if hasIntPrefix(s) {
		if i, err := strconv.ParseInt(s, 0, strconv.IntSize); err == nil {
			return int(i), nil
		} else if isRangeError(err) {
			return 0, ErrOverflow
		}
	}

	// 尝试解析为十进制整数
	if i, err := strconv.Atoi(s); err == nil {
		return i, nil
	} else if isRangeError(err) {
		return 0, ErrOverflow
	}

	// 尝试解析为浮点数
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return float2int(f)
	}

	// 尝试布尔字符串
	switch strings.ToLower(s) {
	case "true", "yes", "y":
		return 1, nil
	case "false", "no", "n":
		return 0, nil
	}

	return 0, ErrInvalidIntString
}

// hasIntPrefix 检查字符串是否包含显式的十六进制或八进制前缀
func hasIntPrefix(s string) bool {
	if len(s) < 2 {
		return false
	}
	prefix := strings.ToLower(s[:2])
	return prefix == "0x" || prefix == "0o"
}
