package valutil

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMustBool(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected bool
		wantErr  bool
	}{
		{"bool true", true, true, false},
		{"bool false", false, false, false},
		{"string true", "true", true, false},
		{"string yes", "yes", true, false},
		{"string false", "false", false, false},
		{"string no", "no", false, false},
		{"empty string", "", false, false},
		{"number string 1", "1", true, false},
		{"number string 0", "0", false, false},
		{"float string 1.22", "1.22", true, false},
		{"float string 1.22 with space", " 1.22 ", true, false},
		{"float string 0.1", "0.1", true, false},
		{"float string -0.1", "-0.1", false, false},
		{"float string -0.1 with space", " -0.1", false, false},
		{"invalid string", "maybe", false, true},
		{"NaN string", "NaN", false, true},
		{"Inf string", "Inf", false, true},
		{"+Inf string", "+Inf", false, true},
		{"-Inf string", "-Inf", false, true},
		{"positive int", 42, true, false},
		{"negative int", -1, false, false},
		{"positive float", 3.14, true, false},
		{"negative float", -0.5, false, false},
		{"float64 Inf", math.Inf(1), false, true},
		{"float64 -Inf", math.Inf(-1), false, true},
		{"float64 NaN", math.NaN(), false, true},
		{"float32 Inf", float32(math.Inf(1)), false, true},
		{"unsupported type", []int{}, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MustBool(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				assert.False(t, Bool(tt.input))
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestBoolWith(t *testing.T) {
	// 成功转换返回转换值
	assert.True(t, BoolWith("yes", false))
	assert.False(t, BoolWith("no", true))

	// 失败转换返回默认值
	assert.True(t, BoolWith("maybe", true))
	assert.False(t, BoolWith("maybe", false))
	assert.True(t, BoolWith([]int{}, true))
}

func TestRand_EdgeCases(t *testing.T) {
	// max == min 应返回 min
	assert.Equal(t, 5, Rand(5, 5))
	assert.Equal(t, 0.5, Rand(0.5, 0.5))

	// max < min 应返回 min
	assert.Equal(t, 10, Rand(10, 5))

	// SecureRand max == min
	v, err := SecureRand(5, 5)
	assert.NoError(t, err)
	assert.Equal(t, 5, v)

	// SecureRand max < min
	_, err = SecureRand(10, 5)
	assert.Error(t, err)
}
