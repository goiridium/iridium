package form

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-playground/form"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/globals"
	"github.com/goiridium/iridium/internal/modelcycle"
)

// modelCodec writes a model as form values and reads it back, a time as a
// wall-clock value in one location: the app's (config TimeZone).
type modelCodec struct {
	encoder *form.Encoder
	decoder *form.Decoder
}

// codecs keeps a modelCodec for each location asked for (codecFor), one per
// app's TimeZone, in each generation of the text types known (text_types.go).
var codecs sync.Map

type codecKey struct {
	loc        *time.Location
	generation uint64
}

// codecFor returns the modelCodec that writes times in loc and knows the text
// types of model, the type of the model it will write or read.
func codecFor(loc *time.Location, model reflect.Type) *modelCodec {
	if loc == nil {
		loc = time.Local
	}
	learnTextTypes(model)
	key := codecKey{loc: loc, generation: textGeneration.Load()}
	if codec, ok := codecs.Load(key); ok {
		return codec.(*modelCodec)
	}
	codec, _ := codecs.LoadOrStore(key, newModelCodec(loc))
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
	registerTextTypes(encoder, decoder, knownTextTypesNow())
	return &modelCodec{encoder: encoder, decoder: decoder}
}

// FormValuesToType decodes form values into a new T. A time without an offset
// is read as a wall-clock time in the TimeZone of ctx's app.
func FormValuesToType[T core.Model](ctx context.Context, values url.Values) (*T, error) {
	var typ T
	err := decodeInto(config.From(ctx).GetLocation(), reflect.TypeFor[T](), &typ, values)
	return &typ, err
}

// ParseTypeToValues encodes a model as form values, its times as wall-clock
// values in the TimeZone of ctx's app. A list of plain values (a []string,
// say) is one key with a value per item, as the browser submits a
// multi-value field, wherever it sits: the encoder writes one nested in a
// repeater row as Items[0].Tags[0], Items[0].Tags[1], so those are folded
// into Items[0].Tags. A model that holds itself, such as a category whose
// children point back at it, is an error: its values would never end.
func ParseTypeToValues[T core.Model](ctx context.Context, typ *T) (url.Values, error) {
	return parseModelToValues(config.From(ctx).GetLocation(), typ)
}

// parseModelToValues encodes model, a pointer to a model, as
// ParseTypeToValues does, its times in loc.
func parseModelToValues(loc *time.Location, model any) (url.Values, error) {
	if err := modelcycle.Check(model); err != nil {
		return nil, err
	}
	values, err := codecFor(loc, reflect.TypeOf(model).Elem()).encoder.Encode(model)
	if err != nil {
		return nil, err
	}
	foldScalarLists(reflect.TypeOf(model).Elem(), values)
	nullsAsValues(reflect.TypeOf(model).Elem(), values)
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
	case sql.NullTime:
		times = []*time.Time{nil}
		if typed.Valid {
			times[0] = &typed.Time
		}
	case *sql.NullTime:
		times = []*time.Time{nil}
		if typed != nil && typed.Valid {
			times[0] = &typed.Time
		}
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
	err := decodeInto(loc, t, model, values)
	return model, err
}

// decodeInto decodes values into model, a pointer to a value of type t.
func decodeInto(loc *time.Location, t reflect.Type, model any, values url.Values) error {
	values = maps.Clone(values)
	valuesAsNulls(t, values)
	nilPointers(t, values)
	return withoutNilPointers(codecFor(loc, t).decoder.Decode(model, values))
}

var valuerType = reflect.TypeFor[sqldriver.Valuer]()

// nullValueField returns the name of the field holding the value of t, when t
// is one of database/sql's null types (sql.NullString, sql.NullTime,
// sql.Null[T], ...): a struct of that value and a Valid flag, which writes
// itself to the database.
func nullValueField(t reflect.Type) (string, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || t.NumField() != 2 {
		return "", false
	}
	if !t.Implements(valuerType) && !reflect.PointerTo(t).Implements(valuerType) {
		return "", false
	}
	if valid, ok := t.FieldByName("Valid"); !ok || valid.Type.Kind() != reflect.Bool {
		return "", false
	}
	for i := range t.NumField() {
		if f := t.Field(i); f.Name != "Valid" && f.IsExported() && !f.Anonymous {
			return f.Name, true
		}
	}
	return "", false
}

// nullsAsValues gives each null value (sql.NullString, ...) a key of its own,
// which is what its field reads: its value, or nothing when it isn't valid.
// The encoder writes only its parts (Nickname.String, Nickname.Valid), which
// stay for a field that names one of them.
func nullsAsValues(model reflect.Type, values url.Values) {
	for _, key := range slices.Collect(maps.Keys(values)) {
		path, ok := strings.CutSuffix(key, ".Valid")
		if !ok {
			continue
		}
		t, ok := fieldutil.ModelFieldType(model, path)
		if !ok {
			continue
		}
		name, ok := nullValueField(t)
		if !ok {
			continue
		}
		if valid := values[key]; len(valid) == 1 && valid[0] == "true" {
			values[path] = slices.Clone(values[path+"."+name])
		} else {
			values[path] = []string{""}
		}
	}
}

// valuesAsNulls reads a null value's own key, which its field writes, into
// its parts for the decoder: the value, valid unless it is empty. The key
// wins over parts beside it, which hold the record's value before the edit.
func valuesAsNulls(model reflect.Type, values url.Values) {
	for _, key := range slices.Collect(maps.Keys(values)) {
		t, ok := fieldutil.ModelFieldType(model, key)
		if !ok {
			continue
		}
		name, ok := nullValueField(t)
		if !ok {
			continue
		}
		value := ""
		if vals := values[key]; len(vals) > 0 {
			value = vals[0]
		}
		delete(values, key)
		values[key+"."+name] = []string{value}
		values[key+".Valid"] = []string{strconv.FormatBool(value != "")}
	}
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
