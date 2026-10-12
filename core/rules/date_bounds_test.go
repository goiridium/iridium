package rules

import (
	"reflect"
	"testing"
	"time"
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
		if err := rule.ValidationCallback(dateOnly, []string{"2026-01-01"}); err != nil {
			t.Errorf("%s refused the bound's own date: %v", name, err)
		}
	}
	if err := TimeAfterOrEqual(newYear).ValidationCallback(dateOnly, []string{"2025-12-31"}); err == nil {
		t.Error("TimeAfterOrEqual accepted the day before")
	}
	if err := TimeAfter(newYear).ValidationCallback(dateOnly, []string{"2026-01-01"}); err == nil {
		t.Error("TimeAfter accepted the bound's own date")
	}
}
