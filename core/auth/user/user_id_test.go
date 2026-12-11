package user

import (
	"math"
	"testing"
)

// FormatID writes an integer key as GetID returns it, and the zero key of a
// model that isn't saved as no ID.
func TestFormatIDIsTheKeysDigitsOrNoID(t *testing.T) {
	type orderKey uint32
	cases := []struct{ got, want string }{
		{FormatID(uint(0)), ""},
		{FormatID(0), ""},
		{FormatID(uint(42)), "42"},
		{FormatID(int8(7)), "7"},
		{FormatID(int64(-3)), "-3"},
		{FormatID(uint64(math.MaxUint64)), "18446744073709551615"},
		{FormatID(int64(math.MinInt64)), "-9223372036854775808"},
		{FormatID(orderKey(9)), "9"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("FormatID = %q, want %q", c.got, c.want)
		}
	}
}

// A session holds its user's ID as text. One written while IDs were numbers
// holds a uint, int or int64 (gob and json decode it differently) and keeps
// its user signed in; zero, a negative number, or anything else is no user.
func TestSessionUserIDReadsTextAndOldNumericIDs(t *testing.T) {
	cases := []struct {
		value any
		want  string
		ok    bool
	}{
		{"7", "7", true},
		{"0b9c3f8e-6d1a-4c55-9a43-2f0d4b3c9e11", "0b9c3f8e-6d1a-4c55-9a43-2f0d4b3c9e11", true},
		{"auth0|5f1d2", "auth0|5f1d2", true},
		{"", "", false},
		{uint(7), "7", true},
		{int(7), "7", true},
		{int64(7), "7", true},
		{uint(0), "", false},
		{int(-1), "", false},
		{int64(-1), "", false},
		{float64(7), "", false},
		{nil, "", false},
	}
	for _, c := range cases {
		got, ok := SessionUserID(c.value)
		if got != c.want || ok != c.ok {
			t.Errorf("SessionUserID(%#v) = %q, %v; want %q, %v", c.value, got, ok, c.want, c.ok)
		}
	}
}
