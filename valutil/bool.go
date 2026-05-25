package valutil

import (
	"math"
	"strconv"
	"strings"
)

// Bool 将任意值转换为布尔值，失败则返回 false
func Bool[T any](value T) bool {
	v, err := MustBool(value)
	if err != nil {
		return false
	}
	return v
}

// BoolWith 将任意值转换为布尔值，失败则返回 defaulted
func BoolWith[T any](value T, defaulted bool) bool {
	v, err := MustBool(value)
	if err != nil {
		return defaulted
	}
	return v
}

// MustBool 将任意值转换为布尔值，如果无法转化则返回err
// 如果传入值是 boolean，直接强制转换返回；
// 如果传入值是 string，则按以下规则转换：
//
//	"true, yes, y" -> true
//	"false, no, n, " -> false
//	"" -> false
//	"0.0···001 ... 1 ... ∞" -> true
//	"-∞ ... -1 ... -0.1 ... 0" -> false
//	"NaN, Inf" -> ERROR
//	"other word" -> ERROR
//
// 如果传入值是 数字，大于零返回 true，否则返回 false
//
//	0.0···001 ... 1 ... ∞ -> true
//	-∞ ... -1 ... -0.1 ... 0 -> false
//	NaN, Inf -> ERROR
//
// 如果传入值是其他类型，则返回 ERROR
func MustBool[T any](value T) (bool, error) {
	switch v := any(value).(type) {
	case bool:
		return v, nil
	case string:
		return str2bool(v)
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr:
		return num2bool(v), nil
	case float32:
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false, ErrInvalidBoolString
		}
		return v > 0, nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false, ErrInvalidBoolString
		}
		return v > 0, nil
	default:
		return false, ErrUnsupportedType
	}
}

// str2bool 将字符串转换为布尔值
func str2bool(s string) (bool, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "true", "yes", "y":
		return true, nil
	case "false", "no", "n", "":
		return false, nil
	default:
		if num, err := strconv.ParseFloat(s, 64); err == nil {
			if math.IsNaN(num) || math.IsInf(num, 0) {
				return false, ErrInvalidBoolString
			}
			return num > 0, nil
		}
		return false, ErrInvalidBoolString
	}
}

// num2bool 将数字转换为布尔值
func num2bool(v interface{}) bool {
	switch n := v.(type) {
	case int:
		return n > 0
	case int8:
		return n > 0
	case int16:
		return n > 0
	case int32:
		return n > 0
	case int64:
		return n > 0
	case uint:
		return n > 0
	case uint8:
		return n > 0
	case uint16:
		return n > 0
	case uint32:
		return n > 0
	case uint64:
		return n > 0
	case uintptr:
		return n > 0
	default:
		return false
	}
}
