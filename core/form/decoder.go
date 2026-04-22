package form

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/form"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/form/formConfig"
	"github.com/iridiumgo/iridium/core/globals"
	"github.com/iridiumgo/iridium/core/logger"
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
		return time.ParseInLocation(globals.RFC3339MilliNoZ, vals[0], config.Config.GetLocation())
	}

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		return parseFunc(vals)
	}, time.Time{})

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		t, err := parseFunc(vals)
		if err != nil {
			return nil, err
		}
		return &t, nil
	}, &time.Time{})

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		if len(vals) == 0 || vals[0] == "" {
			return []time.Time{}, nil
		}
		results := make([]time.Time, 0)
		for _, v := range vals {
			t, err := time.ParseInLocation(globals.RFC3339MilliNoZ, v, config.Config.GetLocation())
			if err != nil {
				return nil, err
			}
			results = append(results, t)
		}
		return results, nil
	}, []time.Time{})

	Decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		if len(vals) == 0 || vals[0] == "" {
			return []*time.Time{}, nil
		}
		results := make([]*time.Time, 0)
		for _, v := range vals {
			t, err := time.ParseInLocation(globals.RFC3339MilliNoZ, v, config.Config.GetLocation())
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
		// Use the server's location to get the wall clock numbers
		return t.In(config.Config.GetLocation()).Format(globals.RFC3339MilliNoZ)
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
func ParseFormToGorilla(values url.Values) url.Values {
	parsed := url.Values{}
	for k, v := range values {
		if len(v) == 0 {
			continue
		}
		parts := strings.Split(k, formConfig.NestedDelimiter)
		last := parts[len(parts)-1]
		if existing, ok := parsed[last]; ok {
			// Two different nested paths share the same terminal segment.
			// The gorilla/form decoder will silently pick one value and drop
			// the other, which corrupts multi-section forms. Log loudly so
			// the conflict surfaces instead of becoming invisible data loss.
			logger.Warn(
				"ParseFormToGorilla: terminal key collision for segment %q (keys share final segment) — value may be dropped by decoder",
				last,
			)
			parsed[last] = append(existing, v...)
		} else {
			parsed[last] = v
		}
	}
	return parsed
}

func FormValuesToType[T core.Model](values url.Values) (*T, error) {
	var typ T
	err := Decoder.Decode(&typ, values)
	return &typ, err
}

func ParseTypeToValues[T core.Model](typ *T) (url.Values, error) {
	return Encoder.Encode(typ)
}
