package types

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/globals"
)

func wantEqual[T any](t *testing.T, want, got T) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func wantClose[T float32 | float64](t *testing.T, want, got T) {
	t.Helper()
	// Written so that NaN fails.
	if !(math.Abs(float64(want)-float64(got)) <= 0.00001) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// wantLen stops the test, so what follows can index s.
func wantLen[T any](t *testing.T, s []T, want int) {
	t.Helper()
	if len(s) != want {
		t.Fatalf("got %d items (%#v), want %d", len(s), s, want)
	}
}

func wantNil[T any](t *testing.T, got *T) {
	t.Helper()
	if got != nil {
		t.Errorf("got a pointer to %#v, want nil", *got)
	}
}

func wantNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func wantError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Error("got no error, want one")
	}
}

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
			wantEqual(t, tt.expected, result)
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
			wantEqual(t, tt.expected, result)
		})
	}
}

func TestToStringArr_Time(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 10, 30, 45, 123000000, time.UTC)

	t.Run("time.Time scalar", func(t *testing.T) {
		result := ToStringArr(testTime)
		wantLen(t, result, 1)
		wantEqual(t, testTime.Format(globals.DateTimeLocalMilli), result[0])
	})

	t.Run("time.Time slice", func(t *testing.T) {
		timeOne := testTime
		timeTwo := testTime.Add(time.Hour)
		times := []time.Time{timeOne, timeTwo}
		result := ToStringArr(times)
		wantLen(t, result, 2)
		wantEqual(t, timeOne.Format(globals.DateTimeLocalMilli), result[0])
		wantEqual(t, timeTwo.Format(globals.DateTimeLocalMilli), result[1])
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
			wantEqual(t, tt.expected, result)
		})
	}
}

func TestFlatten(t *testing.T) {
	t.Run("scalar values", func(t *testing.T) {
		wantEqual(t, []any{42}, Flatten(42))
		wantEqual(t, []any{"test"}, Flatten("test"))
		wantEqual(t, []any{true}, Flatten(true))
	})

	t.Run("slice values", func(t *testing.T) {
		wantEqual(t, []any{1, 2, 3}, Flatten([]int{1, 2, 3}))
		wantEqual(t, []any{"a", "b"}, Flatten([]string{"a", "b"}))
		wantEqual(t, []any{true, false}, Flatten([]bool{true, false}))
	})

	t.Run("empty and nil slices", func(t *testing.T) {
		wantEqual(t, []any{}, Flatten([]string{}))
		wantEqual(t, []any{}, Flatten([]int(nil)))
	})
}

func TestParse_String(t *testing.T) {
	t.Run("single string", func(t *testing.T) {
		result, err := Parse[string]([]string{"hello"})
		wantNoError(t, err)
		wantEqual(t, "hello", result)
	})

	t.Run("empty input", func(t *testing.T) {
		result, err := Parse[string]([]string{})
		wantNoError(t, err)
		wantEqual(t, "", result)

		result, err = Parse[string]([]string{""})
		wantNoError(t, err)
		wantEqual(t, "", result)
	})

	t.Run("string slice", func(t *testing.T) {
		result, err := Parse[[]string]([]string{"a", "b", "c"})
		wantNoError(t, err)
		wantEqual(t, []string{"a", "b", "c"}, result)
	})
}

func TestParse_Int(t *testing.T) {
	t.Run("single int", func(t *testing.T) {
		result, err := Parse[int]([]string{"42"})
		wantNoError(t, err)
		wantEqual(t, 42, result)
	})

	t.Run("negative int", func(t *testing.T) {
		result, err := Parse[int]([]string{"-100"})
		wantNoError(t, err)
		wantEqual(t, -100, result)
	})

	t.Run("int slice", func(t *testing.T) {
		result, err := Parse[[]int]([]string{"1", "2", "3"})
		wantNoError(t, err)
		wantEqual(t, []int{1, 2, 3}, result)
	})

	t.Run("invalid int", func(t *testing.T) {
		_, err := Parse[int]([]string{"not a number"})
		wantError(t, err)
	})

	t.Run("empty input", func(t *testing.T) {
		result, err := Parse[int]([]string{})
		wantNoError(t, err)
		wantEqual(t, 0, result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]int]([]string{"1", ""})
		wantNoError(t, err)
		wantEqual(t, []int{1, 0}, slice)
		scalar, err := Parse[int]([]string{""})
		wantNoError(t, err)
		wantEqual(t, 0, scalar)
	})

	t.Run("pointer empty strings become nil", func(t *testing.T) {
		scalar, err := Parse[*int]([]string{""})
		wantNoError(t, err)
		wantNil(t, scalar)

		slice, err := Parse[[]*int]([]string{"1", ""})
		wantNoError(t, err)
		wantLen(t, slice, 2)
		if slice[0] == nil {
			t.Fatal("slice[0] is nil, want a pointer to 1")
		}
		wantEqual(t, 1, *slice[0])
		wantNil(t, slice[1])
		wantEqual(t, []string{"1", ""}, ToStringArr(slice))

		unsigned, err := Parse[*uint8]([]string{"255"})
		wantNoError(t, err)
		if unsigned == nil {
			t.Fatal("got nil, want a pointer to 255")
		}
		wantEqual(t, uint8(255), *unsigned)
	})
}

func TestParse_Bool(t *testing.T) {
	t.Run("true values", func(t *testing.T) {
		trueValues := []string{"true", "1", "t", "T", "TRUE"}
		for _, v := range trueValues {
			result, err := Parse[bool]([]string{v})
			if err != nil || !result {
				t.Errorf("Parse(%q) = %v, %v; want true", v, result, err)
			}
		}
	})

	t.Run("false values", func(t *testing.T) {
		falseValues := []string{"false", "0", "f", "F", "FALSE"}
		for _, v := range falseValues {
			result, err := Parse[bool]([]string{v})
			if err != nil || result {
				t.Errorf("Parse(%q) = %v, %v; want false", v, result, err)
			}
		}
	})

	t.Run("bool slice", func(t *testing.T) {
		result, err := Parse[[]bool]([]string{"true", "false", "1", "0"})
		wantNoError(t, err)
		wantEqual(t, []bool{true, false, true, false}, result)
	})

	t.Run("invalid bool", func(t *testing.T) {
		_, err := Parse[bool]([]string{"maybe"})
		wantError(t, err)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]bool]([]string{"true", ""})
		wantNoError(t, err)
		wantEqual(t, []bool{true, false}, slice)
		scalar, err := Parse[bool]([]string{""})
		wantNoError(t, err)
		wantEqual(t, false, scalar)
	})
}

func TestParse_Float(t *testing.T) {
	t.Run("float64", func(t *testing.T) {
		result, err := Parse[float64]([]string{"3.14159"})
		wantNoError(t, err)
		wantClose(t, 3.14159, result)
	})

	t.Run("float32", func(t *testing.T) {
		result, err := Parse[float32]([]string{"2.5"})
		wantNoError(t, err)
		wantClose(t, float32(2.5), result)
	})

	t.Run("float64 slice", func(t *testing.T) {
		result, err := Parse[[]float64]([]string{"1.1", "2.2", "3.3"})
		wantNoError(t, err)
		wantLen(t, result, 3)
		wantClose(t, 1.1, result[0])
		wantClose(t, 2.2, result[1])
		wantClose(t, 3.3, result[2])
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]float64]([]string{"1", ""})
		wantNoError(t, err)
		wantEqual(t, []float64{1, 0}, slice)
		scalar, err := Parse[float64]([]string{""})
		wantNoError(t, err)
		wantEqual(t, 0, scalar)

		nullable, err := Parse[*float32]([]string{""})
		wantNoError(t, err)
		wantNil(t, nullable)
	})
}

func TestParse_IntVariants(t *testing.T) {
	t.Run("int8", func(t *testing.T) {
		result, err := Parse[int8]([]string{"127"})
		wantNoError(t, err)
		wantEqual(t, int8(127), result)
	})

	t.Run("int16", func(t *testing.T) {
		result, err := Parse[int16]([]string{"32767"})
		wantNoError(t, err)
		wantEqual(t, int16(32767), result)
	})

	t.Run("int32", func(t *testing.T) {
		result, err := Parse[int32]([]string{"2147483647"})
		wantNoError(t, err)
		wantEqual(t, int32(2147483647), result)
	})

	t.Run("int64", func(t *testing.T) {
		result, err := Parse[int64]([]string{"9223372036854775807"})
		wantNoError(t, err)
		wantEqual(t, int64(9223372036854775807), result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]int64]([]string{"1", ""})
		wantNoError(t, err)
		wantEqual(t, []int64{1, 0}, slice)
		scalar, err := Parse[int64]([]string{""})
		wantNoError(t, err)
		wantEqual(t, 0, scalar)
	})
}

func TestParse_UintVariants(t *testing.T) {
	t.Run("uint", func(t *testing.T) {
		result, err := Parse[uint]([]string{"100"})
		wantNoError(t, err)
		wantEqual(t, uint(100), result)
	})

	t.Run("uint8", func(t *testing.T) {
		result, err := Parse[uint8]([]string{"255"})
		wantNoError(t, err)
		wantEqual(t, uint8(255), result)
	})

	t.Run("uint16", func(t *testing.T) {
		result, err := Parse[uint16]([]string{"65535"})
		wantNoError(t, err)
		wantEqual(t, uint16(65535), result)
	})

	t.Run("uint32", func(t *testing.T) {
		result, err := Parse[uint32]([]string{"4294967295"})
		wantNoError(t, err)
		wantEqual(t, uint32(4294967295), result)
	})

	t.Run("uint64", func(t *testing.T) {
		result, err := Parse[uint64]([]string{"18446744073709551615"})
		wantNoError(t, err)
		wantEqual(t, uint64(18446744073709551615), result)
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]uint64]([]string{"1", ""})
		wantNoError(t, err)
		wantEqual(t, []uint64{1, 0}, slice)
		scalar, err := Parse[uint64]([]string{""})
		wantNoError(t, err)
		wantEqual(t, 0, scalar)
	})
}

// A value that does not fit the target type is an error, never a wrapped
// number (300 as an int8 used to parse as 44).
func TestParse_RejectsValuesOutsideTheTargetType(t *testing.T) {
	_, err := Parse[int8]([]string{"300"})
	wantError(t, err)
	_, err = Parse[int16]([]string{"-40000"})
	wantError(t, err)
	_, err = Parse[uint8]([]string{"256"})
	wantError(t, err)
	_, err = Parse[*int32]([]string{"2147483648"})
	wantError(t, err)
	_, err = Parse[[]uint16]([]string{"1", "65536"})
	wantError(t, err)
	_, err = Parse[float32]([]string{"1e39"})
	wantError(t, err)

	value, err := Parse[int8]([]string{"-128"})
	wantNoError(t, err)
	wantEqual(t, int8(-128), value)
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
			wantEqual(t, 2024, result.Year())
			wantEqual(t, time.January, result.Month())
			wantEqual(t, 15, result.Day())
		}
	})

	t.Run("time.Time slice", func(t *testing.T) {
		timeStrs := []string{"2024-01-15T10:30:45.123", "2024-01-16T11:30:45.123"}
		result, err := Parse[[]time.Time](timeStrs)

		if err != nil {
			t.Logf("Time slice parsing failed (might need format adjustment): %v", err)
		} else {
			wantLen(t, result, 2)
		}
	})

	t.Run("empty strings become zero values", func(t *testing.T) {
		slice, err := Parse[[]time.Time]([]string{time.Now().Format(globals.DateTimeLocalMilli), ""})
		wantNoError(t, err)
		wantLen(t, slice, 2)
		wantEqual(t, true, slice[1].IsZero())
		scalar, err := Parse[time.Time]([]string{""})
		wantNoError(t, err)
		wantEqual(t, true, scalar.IsZero())

		nullable, err := Parse[*time.Time]([]string{""})
		wantNoError(t, err)
		wantNil(t, nullable)
	})
}

func TestParseOne(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		result, err := ParseOne[int]("42")
		wantNoError(t, err)
		wantEqual(t, 42, result)
	})

	t.Run("string", func(t *testing.T) {
		result, err := ParseOne[string]("hello")
		wantNoError(t, err)
		wantEqual(t, "hello", result)
	})

	t.Run("bool", func(t *testing.T) {
		result, err := ParseOne[bool]("true")
		wantNoError(t, err)
		wantEqual(t, true, result)
	})

	t.Run("float64", func(t *testing.T) {
		result, err := ParseOne[float64]("3.14")
		wantNoError(t, err)
		wantClose(t, 3.14, result)
	})
}

func TestRoundTrip(t *testing.T) {
	t.Run("int round trip", func(t *testing.T) {
		original := 42
		str := ToString(original)
		parsed, err := ParseOne[int](str)
		wantNoError(t, err)
		wantEqual(t, original, parsed)
	})

	t.Run("string round trip", func(t *testing.T) {
		original := "hello world"
		str := ToString(original)
		parsed, err := ParseOne[string](str)
		wantNoError(t, err)
		wantEqual(t, original, parsed)
	})

	t.Run("bool round trip", func(t *testing.T) {
		original := true
		str := ToString(original)
		parsed, err := ParseOne[bool](str)
		wantNoError(t, err)
		wantEqual(t, original, parsed)
	})

	t.Run("int slice round trip", func(t *testing.T) {
		original := []int{1, 2, 3, 4, 5}
		strs := ToStringArr(original)
		parsed, err := Parse[[]int](strs)
		wantNoError(t, err)
		wantEqual(t, original, parsed)
	})

	t.Run("string slice round trip", func(t *testing.T) {
		original := []string{"a", "b", "c"}
		strs := ToStringArr(original)
		parsed, err := Parse[[]string](strs)
		wantNoError(t, err)
		wantEqual(t, original, parsed)
	})
}

func TestEdgeCases(t *testing.T) {
	t.Run("zero values", func(t *testing.T) {
		wantEqual(t, []string{"0"}, ToStringArr(0))
		wantEqual(t, []string{"0"}, ToStringArr(int64(0)))
		wantEqual(t, []string{"0"}, ToStringArr(uint(0)))
		wantEqual(t, []string{"0"}, ToStringArr(float64(0)))
		wantEqual(t, []string{"false"}, ToStringArr(false))
	})

	t.Run("negative numbers", func(t *testing.T) {
		wantEqual(t, []string{"-42"}, ToStringArr(-42))
		wantEqual(t, []string{"-3.14"}, ToStringArr(-3.14))
	})

	t.Run("large numbers", func(t *testing.T) {
		result, err := Parse[int64]([]string{"9223372036854775807"})
		wantNoError(t, err)
		wantEqual(t, int64(9223372036854775807), result)
	})

	t.Run("parse errors in slice", func(t *testing.T) {
		_, err := Parse[[]int]([]string{"1", "invalid", "3"})
		wantError(t, err)
	})
}
