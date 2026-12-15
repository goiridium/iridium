package types

import (
	"reflect"
	"testing"
	"time"
)

// ParseType reads what Parse reads, with the type given at run time.
func TestParseTypeMatchesParse(t *testing.T) {
	at := time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)
	seven := 7
	cases := []struct {
		input []string
		typ   reflect.Type
		want  any
	}{
		{[]string{"hello"}, reflect.TypeFor[string](), "hello"},
		{[]string{"42"}, reflect.TypeFor[int](), 42},
		{[]string{""}, reflect.TypeFor[int](), 0},
		{nil, reflect.TypeFor[int](), 0},
		{[]string{"200"}, reflect.TypeFor[uint8](), uint8(200)},
		{[]string{"true"}, reflect.TypeFor[bool](), true},
		{[]string{"1.5"}, reflect.TypeFor[float64](), 1.5},
		{[]string{"2026-12-14T09:30:00Z"}, reflect.TypeFor[time.Time](), at},
		{[]string{"7"}, reflect.TypeFor[*int](), &seven},
		{[]string{""}, reflect.TypeFor[*int](), (*int)(nil)},
		{[]string{"1", "2"}, reflect.TypeFor[[]int](), []int{1, 2}},
		{[]string{"a", "b"}, reflect.TypeFor[[]string](), []string{"a", "b"}},
	}
	for _, tc := range cases {
		got, err := ParseType(tc.input, tc.typ)
		if err != nil {
			t.Errorf("ParseType(%q, %v): %v", tc.input, tc.typ, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ParseType(%q, %v) = %#v, want %#v", tc.input, tc.typ, got, tc.want)
		}
	}
}

// A value that doesn't fit its type, and a type that isn't one of Value's,
// are errors.
func TestParseTypeRefuses(t *testing.T) {
	type status string
	cases := []struct {
		input []string
		typ   reflect.Type
	}{
		{[]string{"abc"}, reflect.TypeFor[int]()},
		{[]string{"300"}, reflect.TypeFor[int8]()},
		{[]string{"x"}, reflect.TypeFor[status]()},
		{[]string{"x"}, reflect.TypeFor[struct{}]()},
		{[]string{"x"}, reflect.TypeFor[map[string]string]()},
		{[]string{"x"}, nil},
	}
	for _, tc := range cases {
		if got, err := ParseType(tc.input, tc.typ); err == nil {
			t.Errorf("ParseType(%q, %v) = %#v, want an error", tc.input, tc.typ, got)
		}
	}
}
