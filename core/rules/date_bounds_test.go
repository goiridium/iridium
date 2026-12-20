package rules

import (
	"reflect"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxform"
)

// A date rule compared a date-only field's value (the date at midnight UTC)
// with its bound as an instant, so a bound written in a zone west of UTC
// refused its own date. It compares the bound as the field holds it.
func TestDateRulesCompareTheBoundAsTheFieldHoldsIt(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	// A date-only field: a value is its date at midnight UTC, and a time is
	// written as the date it falls on, as the time field's codec does.
	dateOnly := NewFieldContext()
	dateOnly.ParseStateFn = func(state []string, _ reflect.Type) (any, bool, error) {
		parsed, err := time.Parse("2006-01-02", state[0][:10])
		return parsed, true, err
	}
	dateOnly.SerializeStateFn = func(value any) ([]string, bool, error) {
		bound, ok := value.(time.Time)
		return []string{bound.Format("2006-01-02")}, ok, nil
	}
	newYear := time.Date(2026, 1, 1, 0, 0, 0, 0, toronto)

	for name, rule := range map[string]*Rule{
		"TimeAfterOrEqual":  TimeAfterOrEqual(newYear),
		"TimeBeforeOrEqual": TimeBeforeOrEqual(newYear),
		"TimeEquals":        TimeEquals(newYear),
	} {
		if err := rule.ValidationCallback(dateOnly.Rule(), []string{"2026-01-01"}); err != nil {
			t.Errorf("%s refused the bound's own date: %v", name, err)
		}
	}
	if err := TimeAfterOrEqual(newYear).ValidationCallback(dateOnly.Rule(), []string{"2025-12-31"}); err == nil {
		t.Error("TimeAfterOrEqual accepted the day before")
	}
	if err := TimeAfter(newYear).ValidationCallback(dateOnly.Rule(), []string{"2026-01-01"}); err == nil {
		t.Error("TimeAfter accepted the bound's own date")
	}
}

// Time() parsed only HH:MM:SS, so it refused "14:45" and the value a
// time-only field posts ("0001-01-01T14:45:00.000"): a time field with
// Rules(rules.Time()) refused every value. It takes HH:MM and HH:MM:SS, and
// a clock the field reads from its own format, but not a value with a date.
func TestTimeAcceptsAClock(t *testing.T) {
	// A time-only field reads its posted value as a clock on year 0, as the
	// time field's codec does; another field reads dates too.
	timeOnly := NewFieldContext()
	timeOnly.ParseStateFn = func(state []string, _ reflect.Type) (any, bool, error) {
		parsed, err := time.Parse("2006-01-02T15:04:05.000", state[0])
		if err != nil {
			return nil, true, err
		}
		return time.Date(0, time.January, 1, parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC), true, nil
	}
	plain := NewFieldContext()

	for _, tc := range []struct {
		ctx   *ctxform.Field[TestStruct]
		value string
		valid bool
	}{
		{plain, "14:45", true},
		{plain, "14:45:30", true},
		{timeOnly, "0001-01-01T14:45:00.000", true},
		{plain, "2026-01-15T14:45:00.000", false},
		{plain, "25:00", false},
		{plain, "soon", false},
	} {
		err := Time().ValidationCallback(tc.ctx.Rule(), []string{tc.value})
		if (err == nil) != tc.valid {
			t.Errorf("Time() on %q: error %v, want valid %t", tc.value, err, tc.valid)
		}
	}
}
