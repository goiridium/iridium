package form

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/go-playground/form"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/globals"
)

var Encoder *form.Encoder
var Decoder *form.Decoder

func init() {
	Decoder = form.NewDecoder()

	// Decoder
	parseFunc := func(vals []string) (time.Time, error) {
		if len(vals) == 0 || vals[0] == "" {
			return time.Time{}, nil
		}
		value := vals[0]
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return parsed, nil
		}
		return time.ParseInLocation(globals.DateTimeLocalMilli, value, config.Config.GetLocation())
	}

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		return parseFunc(vals)
	}, time.Time{})

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		// An empty value is no time at all, as for other pointer fields.
		if len(vals) == 0 || vals[0] == "" {
			return (*time.Time)(nil), nil
		}
		t, err := parseFunc(vals)
		if err != nil {
			return nil, err
		}
		return &t, nil
	}, &time.Time{})

	// In a list, a lone empty value is no times at all; among others, an empty
	// value keeps its place as the zero time (or nil for pointers).
	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		if noValues(vals) {
			return []time.Time{}, nil
		}
		results := make([]time.Time, 0, len(vals))
		for _, v := range vals {
			t, err := parseFunc([]string{v})
			if err != nil {
				return nil, err
			}
			results = append(results, t)
		}
		return results, nil
	}, []time.Time{})

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		if noValues(vals) {
			return []*time.Time{}, nil
		}
		results := make([]*time.Time, 0, len(vals))
		for _, v := range vals {
			if v == "" {
				results = append(results, nil)
				continue
			}
			t, err := parseFunc([]string{v})
			if err != nil {
				return nil, err
			}
			results = append(results, &t)
		}
		return results, nil
	}, []*time.Time{})

	// Encoder
	Encoder = form.NewEncoder()

	// Helper to format time into the zone-less string
	formatFunc := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		// Database time-only values commonly use year zero as a placeholder.
		// Preserve their clock components rather than shifting them across a
		// calendar boundary with a historical timezone offset.
		if t.Year() <= 0 {
			return t.Format(globals.DateTimeLocalMilli)
		}
		// Use the server's location to get the wall clock numbers
		return t.In(config.Config.GetLocation()).Format(globals.DateTimeLocalMilli)
	}

	Encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		t, ok := x.(time.Time)
		if !ok {
			return nil, fmt.Errorf("expected time.Time, got %T", x)
		}

		return []string{formatFunc(t)}, nil
	}, time.Time{})

	Encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		t, ok := x.(*time.Time)
		if !ok {
			return nil, fmt.Errorf("expected *time.Time, got %T", x)
		}
		if t == nil {
			return []string{""}, nil
		}
		return []string{formatFunc(*t)}, nil
	}, &time.Time{})

	Encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		times, ok := x.([]time.Time)
		if !ok {
			return nil, fmt.Errorf("expected []time.Time, got %T", x)
		}
		results := make([]string, len(times))
		for i, t := range times {
			results[i] = formatFunc(t)
		}
		return results, nil
	}, []time.Time{})

	Encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		times, ok := x.([]*time.Time)
		if !ok {
			return nil, fmt.Errorf("expected []*time.Time, got %T", x)
		}
		results := make([]string, len(times))
		for i, t := range times {
			if t != nil {
				results[i] = formatFunc(*t)
			} else {
				results[i] = ""
			}
		}
		return results, nil
	}, []*time.Time{})
}
func FormValuesToType[T core.Model](values url.Values) (*T, error) {
	var typ T
	err := Decoder.Decode(&typ, values)
	return &typ, err
}

// ParseTypeToValues encodes a model as form values. A list of plain values
// (a []string, say) is one key with a value per item, as the browser submits
// a multi-value field, wherever it sits: the encoder writes one nested in a
// repeater row as Items[0].Tags[0], Items[0].Tags[1], so those are folded
// into Items[0].Tags.
func ParseTypeToValues[T core.Model](typ *T) (url.Values, error) {
	return parseModelToValues(typ)
}

// parseModelToValues encodes model, a pointer to a model, as
// ParseTypeToValues does.
func parseModelToValues(model any) (url.Values, error) {
	values, err := Encoder.Encode(model)
	if err != nil {
		return nil, err
	}
	foldScalarLists(reflect.TypeOf(model).Elem(), values)
	return values, nil
}

// formValuesToModel decodes values into a new model of type t, as
// FormValuesToType does, and returns a pointer to it.
func formValuesToModel(t reflect.Type, values url.Values) (any, error) {
	model := reflect.New(t).Interface()
	err := Decoder.Decode(model, values)
	return model, err
}

var listItemKey = regexp.MustCompile(`^(.+)\[(\d+)\]$`)

// foldScalarLists moves the items of each list of plain values from their
// indexed keys to the list's own key, in index order.
func foldScalarLists(model reflect.Type, values url.Values) {
	type item struct {
		index  int
		values []string
	}
	lists := map[string][]item{}
	for key, vals := range values {
		match := listItemKey.FindStringSubmatch(key)
		if match == nil {
			continue
		}
		t, ok := fieldutil.ModelFieldType(model, match[1])
		if !ok || !isScalarList(t) {
			continue
		}
		index, _ := strconv.Atoi(match[2])
		lists[match[1]] = append(lists[match[1]], item{index, vals})
		delete(values, key)
	}
	for key, items := range lists {
		slices.SortFunc(items, func(a, b item) int { return a.index - b.index })
		folded := values[key]
		for _, it := range items {
			folded = append(folded, it.values...)
		}
		values[key] = folded
	}
}

// isScalarList reports whether t is a slice or array of plain values, not of
// structs (repeater rows) or of further lists.
func isScalarList(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Slice && t.Kind() != reflect.Array {
		return false
	}
	elem := t.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	switch elem.Kind() {
	case reflect.Struct:
		return elem == reflect.TypeFor[time.Time]()
	case reflect.Slice, reflect.Array, reflect.Map, reflect.Interface:
		return false
	}
	return true
}

// noValues reports whether a submitted list holds no values: nothing, or one
// empty value.
func noValues(vals []string) bool {
	return len(vals) == 0 || (len(vals) == 1 && vals[0] == "")
}
