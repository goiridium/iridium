package form

import (
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/form"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
)

var encoder *form.Encoder
var decoder *form.Decoder

// RFC3339MilliNoZ is the layout for ISO strings without the 'Z' suffix. Clients don't send TZ info, just their wall clocks
const RFC3339MilliNoZ = "2006-01-02T15:04:05.000"

func init() {
	decoder = form.NewDecoder()

	// Decoder
	parseFunc := func(vals []string) (time.Time, error) {
		if len(vals) == 0 || vals[0] == "" {
			return time.Time{}, nil
		}
		return time.ParseInLocation(RFC3339MilliNoZ, vals[0], config.Config.GetLocation())
	}

	decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
		return parseFunc(vals)
	}, time.Time{})

	decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
		t, err := parseFunc(vals)
		if err != nil {
			return nil, err
		}
		return &t, nil
	}, &time.Time{})

	decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
		if len(vals) == 0 || vals[0] == "" {
			return []time.Time{}, nil
		}
		results := make([]time.Time, 0)
		for _, v := range vals {
			t, err := time.ParseInLocation(RFC3339MilliNoZ, v, config.Config.GetLocation())
			if err != nil {
				return nil, err
			}
			results = append(results, t)
		}
		return results, nil
	}, []time.Time{})

	decoder.RegisterCustomTypeFunc(func(vals []string) (interface{}, error) {
		if len(vals) == 0 || vals[0] == "" {
			return []*time.Time{}, nil
		}
		results := make([]*time.Time, 0)
		for _, v := range vals {
			t, err := time.ParseInLocation(RFC3339MilliNoZ, v, config.Config.GetLocation())
			if err != nil {
				return nil, err
			}
			results = append(results, &t)
		}
		return results, nil
	}, []*time.Time{})

	// Encoder
	encoder = form.NewEncoder()

	// Helper to format time into the zone-less string
	formatFunc := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		// Use the server's location to get the wall clock numbers
		return t.In(config.Config.GetLocation()).Format(RFC3339MilliNoZ)
	}

	encoder.RegisterCustomTypeFunc(func(x interface{}) ([]string, error) {
		return []string{formatFunc(x.(time.Time))}, nil
	}, time.Time{})

	encoder.RegisterCustomTypeFunc(func(x interface{}) ([]string, error) {
		t := x.(*time.Time)
		if t == nil {
			return []string{""}, nil
		}
		return []string{formatFunc(*t)}, nil
	}, &time.Time{})

	encoder.RegisterCustomTypeFunc(func(x interface{}) ([]string, error) {
		times := x.([]time.Time)
		results := make([]string, len(times))
		for i, t := range times {
			results[i] = formatFunc(t)
		}
		return results, nil
	}, []time.Time{})

	encoder.RegisterCustomTypeFunc(func(x interface{}) ([]string, error) {
		times := x.([]*time.Time)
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
		parts := strings.Split(k, "+")
		last := parts[len(parts)-1]
		parsed[last] = v
	}
	return parsed
}

func FormValuesToType[T core.Model](values url.Values) (*T, error) {
	var typ T
	err := decoder.Decode(&typ, values)
	return &typ, err
}

func ParseTypeToValues[T core.Model](typ *T) (url.Values, error) {
	return encoder.Encode(typ)
}
