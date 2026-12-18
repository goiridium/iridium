package form

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/go-playground/form"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/globals"
)

// modelCodec writes a model as form values and reads it back, a time as a
// wall-clock value in one location: the app's (config TimeZone).
type modelCodec struct {
	encoder *form.Encoder
	decoder *form.Decoder
}

// codecs keeps a modelCodec for each location asked for (codecFor): one per
// app's TimeZone.
var codecs sync.Map

// codecFor returns the modelCodec that writes times in loc.
func codecFor(loc *time.Location) *modelCodec {
	if loc == nil {
		loc = time.Local
	}
	if codec, ok := codecs.Load(loc); ok {
		return codec.(*modelCodec)
	}
	codec, _ := codecs.LoadOrStore(loc, newModelCodec(loc))
	return codec.(*modelCodec)
}

func newModelCodec(loc *time.Location) *modelCodec {
	decoder := form.NewDecoder()

	parseFunc := func(vals []string) (time.Time, error) {
		if len(vals) == 0 || vals[0] == "" {
			return time.Time{}, nil
		}
		value := vals[0]
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return parsed, nil
		}
		return time.ParseInLocation(globals.DateTimeLocalMilli, value, loc)
	}

	decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
		return parseFunc(vals)
	}, time.Time{})

	decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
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
	decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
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

	decoder.RegisterCustomTypeFunc(func(vals []string) (any, error) {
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

	encoder := form.NewEncoder()

	// Helper to format time into the zone-less string
	formatFunc := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		// A time of day is kept on 0000-01-01 in UTC, so its clock is read in
		// UTC, never in the app's zone, whose offset that far back is local
		// mean time (Toronto's is -5:17:32). A driver may hand it back in
		// another zone (Postgres's, in the server's), which would move the
		// clock it holds there, even onto another year.
		if utc := t.UTC(); utc.Year() <= 0 {
			return utc.Format(globals.DateTimeLocalMilli)
		}
		// The wall clock in the app's location.
		return t.In(loc).Format(globals.DateTimeLocalMilli)
	}

	encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		t, ok := x.(time.Time)
		if !ok {
			return nil, fmt.Errorf("expected time.Time, got %T", x)
		}

		return []string{formatFunc(t)}, nil
	}, time.Time{})

	encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
		t, ok := x.(*time.Time)
		if !ok {
			return nil, fmt.Errorf("expected *time.Time, got %T", x)
		}
		if t == nil {
			return []string{""}, nil
		}
		return []string{formatFunc(*t)}, nil
	}, &time.Time{})

	encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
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

	encoder.RegisterCustomTypeFunc(func(x any) ([]string, error) {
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
	return &modelCodec{encoder: encoder, decoder: decoder}
}

// FormValuesToType decodes form values into a new T. A time without an offset
// is read as a wall-clock time in the TimeZone of ctx's app.
func FormValuesToType[T core.Model](ctx context.Context, values url.Values) (*T, error) {
	var typ T
	err := codecFor(config.From(ctx).GetLocation()).decoder.Decode(&typ, values)
	return &typ, err
}

// ParseTypeToValues encodes a model as form values, its times as wall-clock
// values in the TimeZone of ctx's app. A list of plain values (a []string,
// say) is one key with a value per item, as the browser submits a
// multi-value field, wherever it sits: the encoder writes one nested in a
// repeater row as Items[0].Tags[0], Items[0].Tags[1], so those are folded
// into Items[0].Tags.
func ParseTypeToValues[T core.Model](ctx context.Context, typ *T) (url.Values, error) {
	return parseModelToValues(config.From(ctx).GetLocation(), typ)
}

// parseModelToValues encodes model, a pointer to a model, as
// ParseTypeToValues does, its times in loc.
func parseModelToValues(loc *time.Location, model any) (url.Values, error) {
	values, err := codecFor(loc).encoder.Encode(model)
	if err != nil {
		return nil, err
	}
	foldScalarLists(reflect.TypeOf(model).Elem(), values)
	return values, nil
}

// exactTimes returns values, what parseModelToValues wrote for the time or
// times at path on model, with an offset on each whose wall clock doesn't say
// which instant it is: it has a fraction of a millisecond, or falls in the
// hour that repeats when the clocks go back. A time field reads both forms.
func exactTimes(loc *time.Location, model any, path string, values []string) []string {
	held, ok := fieldutil.ModelValue(model, path)
	if !ok || !held.CanInterface() {
		return values
	}
	var times []*time.Time
	switch typed := held.Interface().(type) {
	case time.Time:
		times = []*time.Time{&typed}
	case *time.Time:
		times = []*time.Time{typed}
	case []time.Time:
		for i := range typed {
			times = append(times, &typed[i])
		}
	case []*time.Time:
		times = typed
	}
	if len(times) != len(values) {
		return values
	}
	exact := slices.Clone(values)
	for i, t := range times {
		// Without a date (year 0) there is no instant to tell apart.
		if t == nil || t.UTC().Year() <= 0 {
			continue
		}
		local := t.In(loc)
		if local.Format(globals.DateTimeLocalMilli) != values[i] {
			continue
		}
		// RFC 3339 can't write an offset with seconds (local mean time).
		if _, offset := local.Zone(); offset%60 != 0 {
			continue
		}
		if read, err := time.ParseInLocation(globals.DateTimeLocalMilli, values[i], loc); err == nil && !read.Equal(*t) {
			exact[i] = local.Format(time.RFC3339Nano)
		}
	}
	return exact
}

// formValuesToModel decodes values into a new model of type t, as
// FormValuesToType does, its times in loc, and returns a pointer to it.
func formValuesToModel(loc *time.Location, t reflect.Type, values url.Values) (any, error) {
	model := reflect.New(t).Interface()
	err := codecFor(loc).decoder.Decode(model, values)
	return model, err
}

// appLocation is the TimeZone of the app ctx's request belongs to, which
// model times are written and read in as form values.
func appLocation(ctx *ctxform.Erased) *time.Location {
	return erasedConfig(ctx).GetLocation()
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
