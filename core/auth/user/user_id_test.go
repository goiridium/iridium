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
