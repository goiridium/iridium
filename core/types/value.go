package types

import (
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/iridiumgo/iridium/core/globals"
)

// StateValue is the canonical set of types exposed by typed form-state APIs.
// Model hydration separately supports narrower numeric backing types.
type StateValue interface {
	string | bool | int64 | float64 | time.Time |
		*string | *bool | *int64 | *float64 | *time.Time |
		[]string | []bool | []int64 | []float64 | []time.Time |
		[]*string | []*bool | []*int64 | []*float64 | []*time.Time
}

// ToStringArr converts a canonical state scalar or slice to strings.
func ToStringArr[V StateValue](val V) []string {
	rv := reflect.ValueOf(val)
	if !rv.IsValid() {
		return []string{}
	}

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
	return []string{toRawString(val)}
}

// ToString converts a StateValue to a single string.
func ToString[V StateValue](val V) string {
	arr := ToStringArr(val)
	if len(arr) == 0 {
		return ""
	}
	return arr[0]
}

// Flatten converts any StateValue into a slice of interface{}.
func Flatten[V StateValue](val V) []any {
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

// ParseOne is a convenience wrapper to parse a single string into a StateValue.
func ParseOne[V StateValue](input string) (V, error) {
	return Parse[V]([]string{input})
}

// Parse takes a slice of strings and converts them into the target type V.
//
// Usage:
//   - Parse[int64]([]string{"123"})        -> Returns int64(123)
//   - Parse[[]int64]([]string{"1", "2"})   -> Returns []int64{1, 2}
func Parse[V StateValue](input []string) (V, error) {
	var zero V

	switch any(zero).(type) {
	case string:
		if len(input) == 0 {
			return zero, nil
		}
		return any(input[0]).(V), nil

	case []string:
		return any(input).(V), nil

	case int64:
		if len(input) == 0 {
			return zero, nil
		}
		if input[0] == "" {
			return any(int64(0)).(V), nil
		}
		val, err := strconv.ParseInt(input[0], 10, 64)
		return any(val).(V), err

	case []int64:
		out := make([]int64, len(input))
		for i, s := range input {
			if s == "" {
				continue
			}
			val, err := strconv.ParseInt(s, 10, 64)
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
		val, err := time.Parse(globals.DateTimeLocalMilli, input[0])
		return any(val).(V), err

	default:
		// Pointer variants share one reflection path.
		return parseReflection[V](input)
	}
}

// parseReflection handles nullable scalars and slices of nullable scalars.
func parseReflection[V StateValue](input []string) (V, error) {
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

	if targetType == reflect.TypeOf(time.Time{}) {
		t, err := time.Parse(globals.DateTimeLocalMilli, s)
		if err != nil {
			t, err = time.Parse(time.RFC3339, s)
		}
		return reflect.ValueOf(t), err
	}

	k := targetType.Kind()
	switch k {
	case reflect.String:
		return reflect.ValueOf(s), nil
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		return reflect.ValueOf(b), err
	case reflect.Int64:
		i, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(i), nil
	case reflect.Float64:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(f), nil
	default:
		return reflect.Value{}, fmt.Errorf("unsupported type: %v", targetType)
	}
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
	case int64:
		return strconv.FormatInt(t, 10)
	default:
		return fmt.Sprint(t)
	}
}
