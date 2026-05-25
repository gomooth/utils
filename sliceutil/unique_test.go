package sliceutil_test

import (
	"math"
	"testing"

	"github.com/gomooth/utils/sliceutil"

	"github.com/stretchr/testify/assert"
)

func TestUnique(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"empty slice", []int{}, []int{}},
		{"nil slice", nil, nil},
		{"single element", []int{1}, []int{1}},
		{"all unique", []int{1, 2, 3}, []int{1, 2, 3}},
		{"all duplicates", []int{1, 1, 1}, []int{1}},
		{"mixed duplicates", []int{1, 2, 1, 3, 2}, []int{1, 2, 3}},
		{"with zero value", []int{0, 1, 0, 2}, []int{0, 1, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sliceutil.Unique(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUnique_String(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"empty strings", []string{"", ""}, []string{""}},
		{"mixed strings", []string{"a", "b", "a", "c"}, []string{"a", "b", "c"}},
		{"unicode strings", []string{"世界", "hello", "世界"}, []string{"世界", "hello"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sliceutil.Unique(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUnique_CustomType(t *testing.T) {
	type point struct{ x, y int }
	tests := []struct {
		name     string
		input    []point
		expected []point
	}{
		{
			"struct duplicates",
			[]point{{1, 2}, {3, 4}, {1, 2}},
			[]point{{1, 2}, {3, 4}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sliceutil.Unique(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUniqueUnordered(t *testing.T) {
	t.Run("order not guaranteed", func(t *testing.T) {
		input := []int{3, 1, 2, 3, 1}
		result := sliceutil.UniqueUnordered(input)

		assert.Len(t, result, 3)
		assert.ElementsMatch(t, []int{1, 2, 3}, result)
	})
}

func TestUnique_PointerType(t *testing.T) {
	a, b := 1, 2
	tests := []struct {
		name     string
		input    []*int
		expected []*int
	}{
		{
			"pointer duplicates",
			[]*int{&a, &b, &a},
			[]*int{&a, &b},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sliceutil.Unique(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUnique_NaN(t *testing.T) {
	t.Run("Unique keeps first NaN", func(t *testing.T) {
		result := sliceutil.Unique([]float64{math.NaN(), math.NaN(), 1.0, 2.0, 1.0})
		assert.Len(t, result, 3)
		nanCount := 0
		for _, v := range result {
			if math.IsNaN(v) {
				nanCount++
			}
		}
		assert.Equal(t, 1, nanCount)
		// 非NaN部分正确
		assert.Equal(t, []float64{1.0, 2.0}, sliceutil.Unique([]float64{1.0, 2.0, 1.0}))
	})

	t.Run("Unique only NaN", func(t *testing.T) {
		result := sliceutil.Unique([]float64{math.NaN(), math.NaN()})
		assert.Len(t, result, 1)
		assert.True(t, math.IsNaN(result[0]))
	})

	t.Run("UniqueUnordered deduplicates NaN", func(t *testing.T) {
		result := sliceutil.UniqueUnordered([]float64{math.NaN(), math.NaN(), 1.0, 2.0, 1.0})
		assert.Len(t, result, 3)
		nanCount := 0
		for _, v := range result {
			if math.IsNaN(v) {
				nanCount++
			}
		}
		assert.Equal(t, 1, nanCount)
		assert.ElementsMatch(t, []float64{1.0, 2.0}, func() []float64 {
			var res []float64
			for _, v := range result {
				if !math.IsNaN(v) {
					res = append(res, v)
				}
			}
			return res
		}())
	})
}

func TestUnique_Performance(t *testing.T) {
	input := make([]int, 10000)
	for i := 0; i < 10000; i++ {
		input[i] = i % 5000
	}

	t.Run("large slice", func(t *testing.T) {
		result := sliceutil.Unique(input)
		assert.Len(t, result, 5000)
	})
}
