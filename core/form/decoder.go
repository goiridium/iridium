package form

import (
	"fmt"
	"net/url"
	"time"

	"github.com/go-playground/form"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/globals"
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

func ParseTypeToValues[T core.Model](typ *T) (url.Values, error) {
	return Encoder.Encode(typ)
}

// noValues reports whether a submitted list holds no values: nothing, or one
// empty value.
func noValues(vals []string) bool {
	return len(vals) == 0 || (len(vals) == 1 && vals[0] == "")
}
