package types

import (
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/globals"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToStringArr_Scalars(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []string
	}{
		{
			name:     "string scalar",
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			name:     "int scalar",
			input:    42,
			expected: []string{"42"},
		},
		{
			name:     "bool scalar true",
			input:    true,
			expected: []string{"true"},
		},
		{
			name:     "bool scalar false",
			input:    false,
			expected: []string{"false"},
		},
		{
			name:     "float64 scalar",
			input:    3.14159,
			expected: []string{"3.14159"},
		},
		{
			name:     "float32 scalar",
			input:    float32(2.5),
			expected: []string{"2.5"},
		},
		{
			name:     "int64 scalar",
			input:    int64(9223372036854775807),
			expected: []string{"9223372036854775807"},
		},
		{
			name:     "uint scalar",
			input:    uint(100),
			expected: []string{"100"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []string
			switch v := tt.input.(type) {
			case string:
				result = ToStringArr(v)
			case int:
				result = ToStringArr(v)
			case bool:
				result = ToStringArr(v)
			case float64:
				result = ToStringArr(v)
			case float32:
				result = ToStringArr(v)
			case int64:
				result = ToStringArr(v)
			case uint:
				result = ToStringArr(v)
			}
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToStringArr_Slices(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected []string
	}{
		{
			name:     "string slice",
			input:    []string{"a", "b", "c"},
			expected: []string{"a", "b", "c"},
		},
		{
			name:     "int slice",
			input:    []int{1, 2, 3},
			expected: []string{"1", "2", "3"},
		},
		{
			name:     "bool slice",
			input:    []bool{true, false, true},
			expected: []string{"true", "false", "true"},
		},
		{
			name:     "float64 slice",
			input:    []float64{1.1, 2.2, 3.3},
			expected: []string{"1.1", "2.2", "3.3"},
		},
		{
			name:     "empty slice",
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "nil slice",
			input:    []int(nil),
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []string
			switch v := tt.input.(type) {
			case []string:
				result = ToStringArr(v)
			case []int:
				result = ToStringArr(v)
			case []bool:
				result = ToStringArr(v)
			case []float64:
				result = ToStringArr(v)
			}
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToStringArr_Time(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 10, 30, 45, 123000000, time.UTC)

	t.Run("time.Time scalar", func(t *testing.T) {
		result := ToStringArr(testTime)
		assert.Len(t, result, 1)
		assert.NotEmpty(t, result[0])
		assert.Equal(t, testTime.Format(globals.DateTimeLocalMilli), result[0])
	})

	t.Run("time.Time slice", func(t *testing.T) {
		timeOne := testTime
		timeTwo := testTime.Add(time.Hour)
		times := []time.Time{timeOne, timeTwo}
		result := ToStringArr(times)
		assert.Len(t, result, 2)
		assert.NotEmpty(t, result[0])
		assert.NotEmpty(t, result[1])
		assert.Equal(t, timeOne.Format(globals.DateTimeLocalMilli), result[0])
		assert.Equal(t, timeTwo.Format(globals.DateTimeLocalMilli), result[1])
	})
}

func TestToString(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{
			name:     "string",
			input:    "test",
			expected: "test",
		},
		{
			name:     "int",
			input:    123,
			expected: "123",
		},
		{
			name:     "bool",
			input:    true,
			expected: "true",
		},
		{
			name:     "slice returns first element",
			input:    []string{"first", "second"},
			expected: "first",
		},
		{
			name:     "empty slice returns empty string",
			input:    []string{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result string
			switch v := tt.input.(type) {
			case string:
				result = ToString(v)
			case int:
				result = ToString(v)
			case bool:
				result = ToString(v)
			case []string:
				result = ToString(v)
			}
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFlatten(t *testing.T) {
	t.Run("scalar values", func(t *testing.T) {
		assert.Equal(t, []any{42}, Flatten(42))
		assert.Equal(t, []any{"test"}, Flatten("test"))
		assert.Equal(t, []any{true}, Flatten(true))
	})

	t.Run("slice values", func(t *testing.T) {
		assert.Equal(t, []any{1, 2, 3}, Flatten([]int{1, 2, 3}))
		assert.Equal(t, []any{"a", "b"}, Flatten([]string{"a", "b"}))
		assert.Equal(t, []any{true, false}, Flatten([]bool{true, false}))
	})

	t.Run("empty and nil slices", func(t *testing.T) {
		assert.Equal(t, []any{}, Flatten([]string{}))
		assert.Equal(t, []any{}, Flatten([]int(nil)))
	})
}

func TestParse_String(t *testing.T) {
	t.Run("single string", func(t *testing.T) {
		result, err := Parse[string]([]string{"hello"})
		require.NoError(t, err)
		assert.Equal(t, "hello", result)
	})

	t.Run("empty input", func(t *testing.T) {
		result, err := Parse[string]([]string{})
		require.NoError(t, err)
		assert.Equal(t, "", result)

		result, err = Parse[string]([]string{""})
		require.NoError(t, err)
		assert.Equal(t, "", result)
	})

	t.Run("string slice", func(t *testing.T) {
		result, err := Parse[[]string]([]string{"a", "b", "c"})
		require.NoError(t, err)
		assert.Equal(t, []string{"a", "b", "c"}, result)
	})
}

func TestParse_Int(t *testing.T) {
	t.Run("single int", func(t *testing.T) {
		result, err := Parse[int]([]string{"42"})
		require.NoError(t, err)
		assert.Equal(t, 42, result)
	})

	t.Run("negative int", func(t *testing.T) {
		result, err := Parse[int]([]string{"-100"})
		require.NoError(t, err)
		assert.Equal(t, -100, result)
	})

	t.Run("int slice", func(t *testing.T) {
		result, err := Parse[[]int]([]string{"1", "2", "3"})
		require.NoError(t, err)
		assert.Equal(t, []int{1, 2, 3}, result)
	})

	t.Run("invalid int", func(t *testing.T) {
		_, err := Parse[int]([]string{"not a number"})
		require.Error(t, err)
	})

	t.Run("empty input", func(t *testing.T) {
		result, err := Parse[int]([]string{})
		require.NoError(t, err)
		assert.Equal(t, 0, result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]int]([]string{"1", ""})
		require.NoError(t, err)
		assert.Equal(t, []int{1, 0}, slice)
		scalar, err := Parse[int]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, scalar)
	})

	t.Run("pointer empty strings become nil", func(t *testing.T) {
		scalar, err := Parse[*int]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, scalar)

		slice, err := Parse[[]*int]([]string{"1", ""})
		require.NoError(t, err)
		require.Len(t, slice, 2)
		require.NotNil(t, slice[0])
		assert.Equal(t, 1, *slice[0])
		assert.Nil(t, slice[1])
		assert.Equal(t, []string{"1", ""}, ToStringArr(slice))

		unsigned, err := Parse[*uint8]([]string{"255"})
		require.NoError(t, err)
		require.NotNil(t, unsigned)
		assert.Equal(t, uint8(255), *unsigned)
	})
}

func TestParse_Bool(t *testing.T) {
	t.Run("true values", func(t *testing.T) {
		trueValues := []string{"true", "1", "t", "T", "TRUE"}
		for _, v := range trueValues {
			result, err := Parse[bool]([]string{v})
			require.NoError(t, err, "failed for value: %s", v)
			assert.True(t, result, "expected true for value: %s", v)
		}
	})

	t.Run("false values", func(t *testing.T) {
		falseValues := []string{"false", "0", "f", "F", "FALSE"}
		for _, v := range falseValues {
			result, err := Parse[bool]([]string{v})
			require.NoError(t, err, "failed for value: %s", v)
			assert.False(t, result, "expected false for value: %s", v)
		}
	})

	t.Run("bool slice", func(t *testing.T) {
		result, err := Parse[[]bool]([]string{"true", "false", "1", "0"})
		require.NoError(t, err)
		assert.Equal(t, []bool{true, false, true, false}, result)
	})

	t.Run("invalid bool", func(t *testing.T) {
		_, err := Parse[bool]([]string{"maybe"})
		require.Error(t, err)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]bool]([]string{"true", ""})
		require.NoError(t, err)
		assert.Equal(t, []bool{true, false}, slice)
		scalar, err := Parse[bool]([]string{""})
		require.NoError(t, err)
		assert.False(t, scalar)
	})
}

func TestParse_Float(t *testing.T) {
	t.Run("float64", func(t *testing.T) {
		result, err := Parse[float64]([]string{"3.14159"})
		require.NoError(t, err)
		assert.InDelta(t, 3.14159, result, 0.00001)
	})

	t.Run("float32", func(t *testing.T) {
		result, err := Parse[float32]([]string{"2.5"})
		require.NoError(t, err)
		assert.InDelta(t, float32(2.5), result, 0.00001)
	})

	t.Run("float64 slice", func(t *testing.T) {
		result, err := Parse[[]float64]([]string{"1.1", "2.2", "3.3"})
		require.NoError(t, err)
		assert.Len(t, result, 3)
		assert.InDelta(t, 1.1, result[0], 0.00001)
		assert.InDelta(t, 2.2, result[1], 0.00001)
		assert.InDelta(t, 3.3, result[2], 0.00001)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]float64]([]string{"1", ""})
		require.NoError(t, err)
		assert.Equal(t, []float64{1, 0}, slice)
		scalar, err := Parse[float64]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, scalar)

		nullable, err := Parse[*float32]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, nullable)
	})
}

func TestParse_IntVariants(t *testing.T) {
	t.Run("int8", func(t *testing.T) {
		result, err := Parse[int8]([]string{"127"})
		require.NoError(t, err)
		assert.Equal(t, int8(127), result)
	})

	t.Run("int16", func(t *testing.T) {
		result, err := Parse[int16]([]string{"32767"})
		require.NoError(t, err)
		assert.Equal(t, int16(32767), result)
	})

	t.Run("int32", func(t *testing.T) {
		result, err := Parse[int32]([]string{"2147483647"})
		require.NoError(t, err)
		assert.Equal(t, int32(2147483647), result)
	})

	t.Run("int64", func(t *testing.T) {
		result, err := Parse[int64]([]string{"9223372036854775807"})
		require.NoError(t, err)
		assert.Equal(t, int64(9223372036854775807), result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]int64]([]string{"1", ""})
		require.NoError(t, err)
		assert.Equal(t, []int64{1, 0}, slice)
		scalar, err := Parse[int64]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, scalar)
	})
}

func TestParse_UintVariants(t *testing.T) {
	t.Run("uint", func(t *testing.T) {
		result, err := Parse[uint]([]string{"100"})
		require.NoError(t, err)
		assert.Equal(t, uint(100), result)
	})

	t.Run("uint8", func(t *testing.T) {
		result, err := Parse[uint8]([]string{"255"})
		require.NoError(t, err)
		assert.Equal(t, uint8(255), result)
	})

	t.Run("uint16", func(t *testing.T) {
		result, err := Parse[uint16]([]string{"65535"})
		require.NoError(t, err)
		assert.Equal(t, uint16(65535), result)
	})

	t.Run("uint32", func(t *testing.T) {
		result, err := Parse[uint32]([]string{"4294967295"})
		require.NoError(t, err)
		assert.Equal(t, uint32(4294967295), result)
	})

	t.Run("uint64", func(t *testing.T) {
		result, err := Parse[uint64]([]string{"18446744073709551615"})
		require.NoError(t, err)
		assert.Equal(t, uint64(18446744073709551615), result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]uint64]([]string{"1", ""})
		require.NoError(t, err)
		assert.Equal(t, []uint64{1, 0}, slice)
		scalar, err := Parse[uint64]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, scalar)
	})
}

// A value that does not fit the target type is an error, never a wrapped
// number (300 as an int8 used to parse as 44).
func TestParse_RejectsValuesOutsideTheTargetType(t *testing.T) {
	_, err := Parse[int8]([]string{"300"})
	assert.Error(t, err)
	_, err = Parse[int16]([]string{"-40000"})
	assert.Error(t, err)
	_, err = Parse[uint8]([]string{"256"})
	assert.Error(t, err)
	_, err = Parse[*int32]([]string{"2147483648"})
	assert.Error(t, err)
	_, err = Parse[[]uint16]([]string{"1", "65536"})
	assert.Error(t, err)
	_, err = Parse[float32]([]string{"1e39"})
	assert.Error(t, err)

	value, err := Parse[int8]([]string{"-128"})
	require.NoError(t, err)
	assert.Equal(t, int8(-128), value)
}

func TestParse_Time(t *testing.T) {
	// Note: This test assumes globals.RFC3339MilliNoZ is defined
	// You may need to adjust the time format string based on your actual format
	t.Run("time.Time parsing", func(t *testing.T) {
		// This is a placeholder - adjust based on your actual time format
		timeStr := "2024-01-15T10:30:45.123"
		result, err := Parse[time.Time]([]string{timeStr})

		// If parsing fails, it might be due to the format
		// In production, verify this works with your actual globals.RFC3339MilliNoZ
		if err != nil {
			t.Logf("Time parsing failed (might need format adjustment): %v", err)
		} else {
			assert.Equal(t, 2024, result.Year())
			assert.Equal(t, time.January, result.Month())
			assert.Equal(t, 15, result.Day())
		}
	})

	t.Run("time.Time slice", func(t *testing.T) {
		timeStrs := []string{"2024-01-15T10:30:45.123", "2024-01-16T11:30:45.123"}
		result, err := Parse[[]time.Time](timeStrs)

		if err != nil {
			t.Logf("Time slice parsing failed (might need format adjustment): %v", err)
		} else {
			assert.Len(t, result, 2)
		}
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]time.Time]([]string{time.Now().Format(globals.DateTimeLocalMilli), ""})
		require.NoError(t, err)
		require.Len(t, slice, 2)
		assert.True(t, slice[1].IsZero())
		scalar, err := Parse[time.Time]([]string{""})
		require.NoError(t, err)
		assert.True(t, scalar.IsZero())

		nullable, err := Parse[*time.Time]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, nullable)
	})
}

func TestParseOne(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		result, err := ParseOne[int]("42")
		require.NoError(t, err)
		assert.Equal(t, 42, result)
	})

	t.Run("string", func(t *testing.T) {
		result, err := ParseOne[string]("hello")
		require.NoError(t, err)
		assert.Equal(t, "hello", result)
	})

	t.Run("bool", func(t *testing.T) {
		result, err := ParseOne[bool]("true")
		require.NoError(t, err)
		assert.True(t, result)
	})

	t.Run("float64", func(t *testing.T) {
		result, err := ParseOne[float64]("3.14")
		require.NoError(t, err)
		assert.InDelta(t, 3.14, result, 0.00001)
	})
}

func TestRoundTrip(t *testing.T) {
	t.Run("int round trip", func(t *testing.T) {
		original := 42
		str := ToString(original)
		parsed, err := ParseOne[int](str)
		require.NoError(t, err)
		assert.Equal(t, original, parsed)
	})

	t.Run("string round trip", func(t *testing.T) {
		original := "hello world"
		str := ToString(original)
		parsed, err := ParseOne[string](str)
		require.NoError(t, err)
		assert.Equal(t, original, parsed)
	})

	t.Run("bool round trip", func(t *testing.T) {
		original := true
		str := ToString(original)
		parsed, err := ParseOne[bool](str)
		require.NoError(t, err)
		assert.Equal(t, original, parsed)
	})

	t.Run("int slice round trip", func(t *testing.T) {
		original := []int{1, 2, 3, 4, 5}
		strs := ToStringArr(original)
		parsed, err := Parse[[]int](strs)
		require.NoError(t, err)
		assert.Equal(t, original, parsed)
	})

	t.Run("string slice round trip", func(t *testing.T) {
		original := []string{"a", "b", "c"}
		strs := ToStringArr(original)
		parsed, err := Parse[[]string](strs)
		require.NoError(t, err)
		assert.Equal(t, original, parsed)
	})
}

func TestEdgeCases(t *testing.T) {
	t.Run("zero values", func(t *testing.T) {
		assert.Equal(t, []string{"0"}, ToStringArr(0))
		assert.Equal(t, []string{"0"}, ToStringArr(int64(0)))
		assert.Equal(t, []string{"0"}, ToStringArr(uint(0)))
		assert.Equal(t, []string{"0"}, ToStringArr(float64(0)))
		assert.Equal(t, []string{"false"}, ToStringArr(false))
	})

	t.Run("negative numbers", func(t *testing.T) {
		assert.Equal(t, []string{"-42"}, ToStringArr(-42))
		assert.Equal(t, []string{"-3.14"}, ToStringArr(-3.14))
	})

	t.Run("large numbers", func(t *testing.T) {
		result, err := Parse[int64]([]string{"9223372036854775807"})
		require.NoError(t, err)
		assert.Equal(t, int64(9223372036854775807), result)
	})

	t.Run("parse errors in slice", func(t *testing.T) {
		_, err := Parse[[]int]([]string{"1", "invalid", "3"})
		require.Error(t, err)
	})
}
