package sliceutil

import "math"

// Unique 返回去重后的切片，保持原始顺序
func Unique[T comparable](vals []T) []T {
	if vals == nil {
		return nil
	}

	set := make(map[T]struct{}, len(vals))
	for _, val := range vals {
		set[val] = struct{}{}
	}

	res := make([]T, 0, len(set))
	nanAdded := false
	for _, val := range vals {
		if _, ok := set[val]; ok {
			res = append(res, val)
			delete(set, val)
		} else if !nanAdded && isFloatNaN(val) {
			res = append(res, val)
			nanAdded = true
		}
	}

	return res
}

// UniqueUnordered 返回去重后的切片，不保证顺序
func UniqueUnordered[T comparable](vals []T) []T {
	if vals == nil {
		return nil
	}

	set := make(map[T]struct{}, len(vals))
	for _, val := range vals {
		set[val] = struct{}{}
	}

	res := make([]T, 0, len(set))
	nanAdded := false
	for val := range set {
		if isFloatNaN(val) {
			if !nanAdded {
				res = append(res, val)
				nanAdded = true
			}
		} else {
			res = append(res, val)
		}
	}

	return res
}

// isFloatNaN 检查值是否为 float 类型的 NaN
func isFloatNaN[T comparable](v T) bool {
	switch val := any(v).(type) {
	case float32:
		return math.IsNaN(float64(val))
	case float64:
		return math.IsNaN(val)
	}
	return false
}
