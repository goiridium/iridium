package types

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	"github.com/goiridium/iridium/core/globals"
)

type Number interface {
	float64 | float32 | int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

// SingleValue represents the primitive scalar types.
type SingleValue interface {
	Number |
		string | bool | time.Time
}

// Value represents all supported scalar and slice types.
type Value interface {
	[]float64 | []float32 |
		[]int | []int8 | []int16 | []int32 | []int64 |
		[]uint | []uint8 | []uint16 | []uint32 | []uint64 |
		[]string | []bool | []time.Time |
		*float64 | *float32 |
		*int | *int8 | *int16 | *int32 | *int64 |
		*uint | *uint8 | *uint16 | *uint32 | *uint64 |
		*string | *bool | *time.Time |
		[]*float64 | []*float32 |
		[]*int | []*int8 | []*int16 | []*int32 | []*int64 |
		[]*uint | []*uint8 | []*uint16 | []*uint32 | []*uint64 |
		[]*string | []*bool | []*time.Time |
		SingleValue // Embed SingleValue to include scalars
}

// ---------------------------------------------------------------------
// TO STRING (Serialization)
// ---------------------------------------------------------------------

// ToStringArr accepts ANY supported Value (scalar or slice) and returns it as a slice of strings.
func ToStringArr[V Value](val V) []string {
	rv := reflect.ValueOf(val)
	if !rv.IsValid() {
		return []string{}
	}

	// Handle Slices
	if rv.Kind() == reflect.Slice {
		if rv.IsNil() || rv.Len() == 0 {
			return []string{}
		}
		out := make([]string, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = toRawString(rv.Index(i).Interface())
		}
		return out
	}
	// Handle Scalars
	return []string{toRawString(val)}
}

// ToString converts a Value type to a single string.
func ToString[V Value](val V) string {
	arr := ToStringArr(val)
	if len(arr) == 0 {
		return ""
	}
	return arr[0]
}

// Flatten converts any Value into a slice of interface{}.
func Flatten[V Value](val V) []any {
	rv := reflect.ValueOf(val)
	if !rv.IsValid() {
		return []any{}
	}
	if rv.Kind() == reflect.Slice {
		if rv.IsNil() {
			return []any{}
		}
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = rv.Index(i).Interface()
		}
		return out
	}
	return []any{val}
}

// ---------------------------------------------------------------------
// FROM STRING (Deserialization)
// ---------------------------------------------------------------------

// ParseOne is a convenience wrapper to parse a single string into a Value.
func ParseOne[V Value](input string) (V, error) {
	return Parse[V]([]string{input})
}

// Parse takes a slice of strings and converts them into the target type V.
//
// Usage:
//   - Parse[int]([]string{"123"})        -> Returns int(123)
//   - Parse[[]int]([]string{"1", "2"})   -> Returns []int{1, 2}
func Parse[V Value](input []string) (V, error) {
	var zero V

	// FAST PATH: Type switch on the generic type V
	switch any(zero).(type) {
	case string:
		if len(input) == 0 {
			return zero, nil
		}
		return any(input[0]).(V), nil

	case []string:
		return any(input).(V), nil

	case int:
		if len(input) == 0 {
			return zero, nil
		}
		if input[0] == "" {
			return any(0).(V), nil
		}
		val, err := strconv.Atoi(input[0])
		return any(val).(V), err

	case []int:
		out := make([]int, len(input))
		for i, s := range input {
			if s == "" {
				continue
			}
			val, err := strconv.Atoi(s)
			if err != nil {
				return zero, err
			}
			out[i] = val
		}
		return any(out).(V), nil

	case bool:
		if len(input) == 0 {
			return zero, nil
		}
		if input[0] == "" {
			return any(false).(V), nil
		}
		val, err := strconv.ParseBool(input[0])
		return any(val).(V), err

	case []bool:
		out := make([]bool, len(input))
		for i, s := range input {
			if s == "" {
				continue
			}
			val, err := strconv.ParseBool(s)
			if err != nil {
				return zero, err
			}
			out[i] = val
		}
		return any(out).(V), nil

	case time.Time:
		if len(input) == 0 || input[0] == "" {
			return zero, nil
		}
		val, err := parseTime(input[0])
		return any(val).(V), err

	default:
		// SLOW PATH: Fallback to reflection for niche types
		return parseReflection[V](input)
	}
}

// parseReflection handles the "long tail" of types (int8, uint64, etc.)
func parseReflection[V Value](input []string) (V, error) {
	var result V
	ptrVal := reflect.ValueOf(&result).Elem()
	targetType := ptrVal.Type()

	if targetType.Kind() == reflect.Slice {
		sliceVal := reflect.MakeSlice(targetType, len(input), len(input))
		elemType := targetType.Elem()
		for i, s := range input {
			parsedVal, err := parseSingleReflect(s, elemType)
			if err != nil {
				return result, err
			}
			sliceVal.Index(i).Set(parsedVal)
		}
		ptrVal.Set(sliceVal)
		return result, nil
	}

	if len(input) > 0 {
		parsedVal, err := parseSingleReflect(input[0], targetType)
		if err != nil {
			return result, err
		}
		ptrVal.Set(parsedVal)
	}
	return result, nil
}

// parseSingle converts a string to a specific reflect.Value based on targetType
func parseSingleReflect(s string, targetType reflect.Type) (reflect.Value, error) {
	if targetType.Kind() == reflect.Ptr {
		if s == "" {
			return reflect.Zero(targetType), nil
		}
		value, err := parseSingleReflect(s, targetType.Elem())
		if err != nil {
			return reflect.Value{}, err
		}
		pointer := reflect.New(targetType.Elem())
		pointer.Elem().Set(value)
		return pointer, nil
	}

	if s == "" {
		return reflect.Zero(targetType), nil
	}

	// Handle Time specifically
	if targetType == reflect.TypeOf(time.Time{}) {
		t, err := parseTime(s)
		return reflect.ValueOf(t), err
	}

	k := targetType.Kind()
	switch k {
	case reflect.String:
		return reflect.ValueOf(s), nil
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		return reflect.ValueOf(b), err
	// Parse with the target's size so a value that does not fit is an error
	// rather than wrapping around (300 as an int8 would become 44).
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(s, 10, targetType.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(i).Convert(targetType), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(s, 10, targetType.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(u).Convert(targetType), nil
	case reflect.Float64, reflect.Float32:
		f, err := strconv.ParseFloat(s, targetType.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return reflect.Value{}, fmt.Errorf("%q is not a finite number", s)
		}
		return reflect.ValueOf(f).Convert(targetType), nil
	default:
		return reflect.Value{}, fmt.Errorf("unsupported type: %v", targetType)
	}
}

// parseTime reads a time in the form state's layout (the browser's wall clock,
// as UTC), or else in RFC 3339. Every parse path uses it, so time.Time and
// *time.Time accept the same text.
func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(globals.DateTimeLocalMilli, s)
	if err == nil {
		return t, nil
	}
	if t, rfcErr := time.Parse(time.RFC3339, s); rfcErr == nil {
		return t, nil
	}
	return time.Time{}, err
}

// toRawString is the internal engine for conversion to string.
func toRawString(v any) string {
	if v == nil {
		return ""
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return ""
		}
		return toRawString(rv.Elem().Interface())
	}

	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case time.Time:
		return t.Format(globals.DateTimeLocalMilli)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case int32:
		return strconv.FormatInt(int64(t), 10)
	case uint:
		return strconv.FormatUint(uint64(t), 10)
	case uint64:
		return strconv.FormatUint(t, 10)
	default:
		return fmt.Sprint(t)
	}
}
