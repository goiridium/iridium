package widgets

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"slices"
)

// chartJSON marshals a chart's categories or series. A number that isn't
// finite (a rate of 0/0, growth from zero) has no JSON form, and
// json.Marshal refuses the whole value for one, so the chart lost every
// series. Such a number is written as null, which Chart.js leaves out.
func chartJSON(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	var unsupported *json.UnsupportedValueError
	if !errors.As(err, &unsupported) {
		return data, err
	}
	return json.Marshal(finite(reflect.ValueOf(v)))
}

// chartHasNoValues reports whether a chart's series, as chartJSON wrote them,
// hold nothing to draw: there are none, or each one's data is missing, empty
// or all null. Zeros are values. So is a shape the chart doesn't read, whose
// bare axes say that the data was given wrongly, not that there is none.
func chartHasNoValues(seriesJSON []byte) bool {
	var series []any
	if err := json.Unmarshal(seriesJSON, &series); err != nil {
		return false
	}
	return !slices.ContainsFunc(series, func(values any) bool {
		if entry, ok := values.(map[string]any); ok {
			data, given := entry["data"]
			delete(entry, "name")
			if !given && len(entry) > 0 {
				return true
			}
			values = data
		}
		if list, ok := values.([]any); ok {
			return slices.ContainsFunc(list, func(value any) bool { return value != nil })
		}
		return values != nil
	})
}

// finite is v with each NaN or infinite number in its maps, slices, arrays,
// pointers and interfaces made nil. Other values are kept as they are.
func finite(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Invalid:
		return nil
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
			return nil
		}
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return finite(v.Elem())
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = finite(v.Index(i))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := reflect.MakeMapWithSize(reflect.MapOf(v.Type().Key(), reflect.TypeFor[any]()), v.Len())
		for entry := v.MapRange(); entry.Next(); {
			value := finite(entry.Value())
			out.SetMapIndex(entry.Key(), reflect.ValueOf(&value).Elem())
		}
		return out.Interface()
	}
	return v.Interface()
}
