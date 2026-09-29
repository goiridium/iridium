package types

import (
	"testing"
	"time"
)

// Parse has a fast path for a few types and reflection for the rest, and the
// two disagreed: Parse[time.Time] refused an RFC 3339 time that
// Parse[*time.Time] and Parse[[]time.Time] accepted, so a typed hook read a
// value one way and its pointer twin another.
func TestParseReadsATimeTheSameWayOnEveryPath(t *testing.T) {
	for _, input := range []string{"2026-09-29T10:30:00.000", "2026-09-29T10:30:00Z", "2026-09-29T10:30:00+02:00", "not a time"} {
		value, valueErr := Parse[time.Time]([]string{input})
		pointer, pointerErr := Parse[*time.Time]([]string{input})
		slice, sliceErr := Parse[[]time.Time]([]string{input})
		if (valueErr == nil) != (pointerErr == nil) || (valueErr == nil) != (sliceErr == nil) {
			t.Errorf("%q: time.Time err %v, *time.Time err %v, []time.Time err %v", input, valueErr, pointerErr, sliceErr)
			continue
		}
		if valueErr != nil {
			continue
		}
		if !pointer.Equal(value) || !slice[0].Equal(value) {
			t.Errorf("%q: time.Time %v, *time.Time %v, []time.Time %v", input, value, *pointer, slice[0])
		}
	}
}

// A float read from form state is a number the user typed; NaN and the
// infinities are not, and every numeric rule refuses them.
func TestParseRefusesNonFiniteFloats(t *testing.T) {
	for _, input := range []string{"NaN", "Inf", "-Inf", "+Infinity"} {
		if value, err := Parse[float64]([]string{input}); err == nil {
			t.Errorf("Parse[float64](%q) = %v, want an error", input, value)
		}
		if value, err := Parse[*float32]([]string{input}); err == nil {
			t.Errorf("Parse[*float32](%q) = %v, want an error", input, *value)
		}
		if value, err := Parse[[]float64]([]string{"1.5", input}); err == nil {
			t.Errorf("Parse[[]float64](1.5, %q) = %v, want an error", input, value)
		}
	}
}
