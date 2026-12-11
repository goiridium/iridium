package form_test

import (
	"context"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
)

type TestStruct struct {
	Id        uint
	Name      string
	Age       int
	BirthDate time.Time
}

type integerBackingTypes struct {
	Integer          int
	NullableInteger  *int
	NullableUint8    *uint8
	Integers         []int
	NullableIntegers []*int
}

type supportedDeserializationModel struct {
	Id uint

	String  string
	Boolean bool
	Float32 float32
	Float64 float64

	Int   int
	Int8  int8
	Int16 int16
	Int32 int32
	Int64 int64

	Uint   uint
	Uint8  uint8
	Uint16 uint16
	Uint32 uint32
	Uint64 uint64

	Time          time.Time
	NullableInt   *int
	NullableUint8 *uint8
	NullableTime  *time.Time

	Strings  []string
	Booleans []bool
	Float32s []float32
	Float64s []float64

	Ints   []int
	Int8s  []int8
	Int16s []int16
	Int32s []int32
	Int64s []int64

	Uints   []uint
	Uint8s  []uint8
	Uint16s []uint16
	Uint32s []uint32
	Uint64s []uint64

	Times          []time.Time
	NullableInts   []*int
	NullableUint8s []*uint8
	NullableTimes  []*time.Time
}

func (m supportedDeserializationModel) GetID() uint { return m.Id }

func (integerBackingTypes) GetID() uint { return 0 }

func (t TestStruct) GetID() uint { return t.Id }

func pointerTo[T any](value T) *T { return &value }

// ParseFormToGorilla was removed in the dual-path refactor - form data
// arrives already gorilla-shaped because the HTML form name IS the
// field's data path. The dedicated translation step is no longer
// needed (see core/field/base_field_resolvable.go for the rationale).

func TestFormValuesToType(t *testing.T) {
	t.Run("deserializes supported backing types into a model", func(t *testing.T) {
		timeOneRaw := "2026-07-17T14:30:00-04:00"
		timeTwoRaw := "2026-07-18T15:45:00-04:00"
		timeOne, err := time.Parse(time.RFC3339, timeOneRaw)
		if err != nil {
			t.Fatal(err)
		}
		timeTwo, err := time.Parse(time.RFC3339, timeTwoRaw)
		if err != nil {
			t.Fatal(err)
		}
		result, err := form.FormValuesToType[supportedDeserializationModel](context.Background(), url.Values{
			"Id":             {"42"},
			"String":         {"Iridium"},
			"Boolean":        {"true"},
			"Float32":        {"3.25"},
			"Float64":        {"6.5"},
			"Int":            {"-1"},
			"Int8":           {"-8"},
			"Int16":          {"-16"},
			"Int32":          {"-32"},
			"Int64":          {"-64"},
			"Uint":           {"1"},
			"Uint8":          {"8"},
			"Uint16":         {"16"},
			"Uint32":         {"32"},
			"Uint64":         {"64"},
			"Time":           {timeOneRaw},
			"NullableInt":    {"101"},
			"NullableUint8":  {"202"},
			"NullableTime":   {timeTwoRaw},
			"Strings":        {"one", "two"},
			"Booleans":       {"true", "false"},
			"Float32s":       {"1.25", "2.5"},
			"Float64s":       {"2.25", "4.5"},
			"Ints":           {"-1", "1"},
			"Int8s":          {"-8", "8"},
			"Int16s":         {"-16", "16"},
			"Int32s":         {"-32", "32"},
			"Int64s":         {"-64", "64"},
			"Uints":          {"1", "2"},
			"Uint8s":         {"8", "9"},
			"Uint16s":        {"16", "17"},
			"Uint32s":        {"32", "33"},
			"Uint64s":        {"64", "65"},
			"Times":          {timeOneRaw, timeTwoRaw},
			"NullableInts":   {"101", "102"},
			"NullableUint8s": {"201", "202"},
			"NullableTimes":  {timeOneRaw, timeTwoRaw},
		})
		if err != nil {
			t.Fatal(err)
		}

		expected := &supportedDeserializationModel{
			Id:             42,
			String:         "Iridium",
			Boolean:        true,
			Float32:        3.25,
			Float64:        6.5,
			Int:            -1,
			Int8:           -8,
			Int16:          -16,
			Int32:          -32,
			Int64:          -64,
			Uint:           1,
			Uint8:          8,
			Uint16:         16,
			Uint32:         32,
			Uint64:         64,
			Time:           timeOne,
			NullableInt:    pointerTo(101),
			NullableUint8:  pointerTo(uint8(202)),
			NullableTime:   pointerTo(timeTwo),
			Strings:        []string{"one", "two"},
			Booleans:       []bool{true, false},
			Float32s:       []float32{1.25, 2.5},
			Float64s:       []float64{2.25, 4.5},
			Ints:           []int{-1, 1},
			Int8s:          []int8{-8, 8},
			Int16s:         []int16{-16, 16},
			Int32s:         []int32{-32, 32},
			Int64s:         []int64{-64, 64},
			Uints:          []uint{1, 2},
			Uint8s:         []uint8{8, 9},
			Uint16s:        []uint16{16, 17},
			Uint32s:        []uint32{32, 33},
			Uint64s:        []uint64{64, 65},
			Times:          []time.Time{timeOne, timeTwo},
			NullableInts:   []*int{pointerTo(101), pointerTo(102)},
			NullableUint8s: []*uint8{pointerTo(uint8(201)), pointerTo(uint8(202))},
			NullableTimes:  []*time.Time{pointerTo(timeOne), pointerTo(timeTwo)},
		}
		if !reflect.DeepEqual(result, expected) {
			t.Fatalf("expected fully hydrated model\nexpected: %#v\nactual:   %#v", expected, result)
		}
	})

	t.Run("preserves integer empty-value cardinality", func(t *testing.T) {
		result, err := form.FormValuesToType[integerBackingTypes](context.Background(), url.Values{
			"Integer":          {""},
			"NullableInteger":  {""},
			"NullableUint8":    {""},
			"Integers":         {"1", ""},
			"NullableIntegers": {"1", ""},
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.Integer != 0 || result.NullableInteger != nil || result.NullableUint8 != nil {
			t.Fatalf("expected scalar zero and nil, got %#v", result)
		}
		if !reflect.DeepEqual(result.Integers, []int{1, 0}) {
			t.Fatalf("expected positional integer zeros, got %#v", result.Integers)
		}
		if len(result.NullableIntegers) != 2 || result.NullableIntegers[0] == nil || *result.NullableIntegers[0] != 1 || result.NullableIntegers[1] != nil {
			t.Fatalf("expected positional nullable integers, got %#v", result.NullableIntegers)
		}
	})

	t.Run("hydrates nullable uint8 values using the backing model type", func(t *testing.T) {
		result, err := form.FormValuesToType[integerBackingTypes](context.Background(), url.Values{"NullableUint8": {"255"}})
		if err != nil {
			t.Fatal(err)
		}
		if result.NullableUint8 == nil || *result.NullableUint8 != 255 {
			t.Fatalf("expected pointer to uint8(255), got %#v", result.NullableUint8)
		}

		if _, err := form.FormValuesToType[integerBackingTypes](context.Background(), url.Values{"NullableUint8": {"256"}}); err == nil {
			t.Fatal("expected uint8 overflow to fail model hydration")
		}
	})

	t.Run("decodes basic values and custom time format", func(t *testing.T) {
		input := url.Values{
			"Name":      []string{"Alice"},
			"Age":       []string{"25"},
			"BirthDate": []string{"2023-10-25T00:00:00.000"},
		}

		result, err := form.FormValuesToType[TestStruct](context.Background(), input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		expectedDate, _ := time.ParseInLocation("2006-01-02", "2023-10-25", apptest.Config().TimeZone)

		expected := &TestStruct{
			Name:      "Alice",
			Age:       25,
			BirthDate: expectedDate,
		}

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("Expected %+v, got %+v", expected, result)
		}
	})

	t.Run("handles empty time string gracefully", func(t *testing.T) {
		input := url.Values{
			"Name":      []string{"Bob"},
			"BirthDate": []string{""}, // Should be zero time
		}

		result, err := form.FormValuesToType[TestStruct](context.Background(), input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if !result.BirthDate.IsZero() {
			t.Error("Expected zero time for empty date string")
		}
	})

	t.Run("decodes timezone-aware RFC3339 values", func(t *testing.T) {
		result, err := form.FormValuesToType[TestStruct](context.Background(), url.Values{
			"BirthDate": {"2026-07-01T10:30:00-04:00"},
		})
		if err != nil {
			t.Fatal(err)
		}
		expected := time.Date(2026, time.July, 1, 14, 30, 0, 0, time.UTC)
		if !result.BirthDate.Equal(expected) {
			t.Fatalf("expected %v, got %v", expected, result.BirthDate)
		}
	})

}

func TestParseTypeToValues(t *testing.T) {
	t.Run("encodes struct to url values", func(t *testing.T) {
		input := &TestStruct{
			Name: "Charlie",
			Age:  40,
		}

		values, err := form.ParseTypeToValues(context.Background(), input)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if values.Get("Name") != "Charlie" {
			t.Errorf("Expected name Charlie, got %s", values.Get("name"))
		}
		if values.Get("Age") != "40" {
			t.Errorf("Expected age 40, got %s", values.Get("age"))
		}
	})

	t.Run("encodes a list of plain values in a repeater row under its own key", func(t *testing.T) {
		type row struct {
			Name string
			Tags []string
			Rank []int
		}
		type model struct {
			Tags []string
			Rows []row
		}
		values, err := form.ParseTypeToValues(context.Background(), &model{
			Tags: []string{"a", "b"},
			Rows: []row{{Name: "first", Tags: []string{"x", "y", "z", "w", "v", "u", "t", "s", "r", "q", "p"}, Rank: []int{3, 1}}, {Name: "second"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		want := url.Values{
			"Tags":         {"a", "b"},
			"Rows[0].Name": {"first"}, "Rows[0].Tags": {"x", "y", "z", "w", "v", "u", "t", "s", "r", "q", "p"}, "Rows[0].Rank": {"3", "1"},
			"Rows[1].Name": {"second"},
		}
		if !reflect.DeepEqual(values, want) {
			t.Fatalf("got %v\nwant %v", values, want)
		}
		// The browser's submission of the same values decodes back.
		decoded, err := form.FormValuesToType[model](context.Background(), values)
		if err != nil || !reflect.DeepEqual(decoded.Rows[0].Tags, []string{"x", "y", "z", "w", "v", "u", "t", "s", "r", "q", "p"}) || !reflect.DeepEqual(decoded.Rows[0].Rank, []int{3, 1}) {
			t.Fatalf("round trip: %+v %v", decoded, err)
		}
	})

	t.Run("preserves year-zero time-only clock values", func(t *testing.T) {
		originalLocation := apptest.Config().TimeZone
		apptest.Config().TimeZone, _ = time.LoadLocation("America/Toronto")
		t.Cleanup(func() { apptest.Config().TimeZone = originalLocation })

		input := &TestStruct{
			BirthDate: time.Date(0, time.January, 1, 0, 1, 12, 0, time.UTC),
		}
		values, err := form.ParseTypeToValues(context.Background(), input)
		if err != nil {
			t.Fatal(err)
		}
		if got := values.Get("BirthDate"); got != "0000-01-01T00:01:12.000" {
			t.Fatalf("expected the time-only clock to remain unchanged, got %q", got)
		}
	})
}
