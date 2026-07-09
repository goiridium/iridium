package rules

import (
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/globals"
)

// Helper to parse time for test setup
func p(layout, value string) time.Time {
	t, _ := time.Parse(layout, value)
	return t
}

func TestDateTime(t *testing.T) {
	ctx := NewFieldContext()
	rule := DateTime()

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01"}); err == nil {
		t.Error("expected fail with only date")
	}

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T10:00:00.000"}); err != nil {
		t.Error("expected pass with RFC format in simple Date rule")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected pass with empty values")
	}
}

func TestDate(t *testing.T) {
	ctx := NewFieldContext()
	rule := Date()

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01"}); err != nil {
		t.Error("expected pass with valid date")
	}

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T10:00:00"}); err == nil {
		t.Error("expected fail with RFC format in simple Date rule")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected pass with empty values")
	}
}

func TestTime(t *testing.T) {
	ctx := NewFieldContext()
	rule := Time()

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01"}); err == nil {
		t.Error("expected fail")
	}

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T10:00:00"}); err == nil {
		t.Error("expected fail")
	}

	if err := rule.ValidationCallback(ctx, []string{"10:00:05"}); err != nil {
		t.Error("expected pass with empty values")
	}

	if err := rule.ValidationCallback(ctx, []string{"10:00:05.123"}); err != nil {
		t.Error("expected pass with empty values")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected pass with empty values")
	}
}

func TestDateAfter(t *testing.T) {
	ctx := NewFieldContext()
	date := p(globals.DateTimeLocalMilli, "2024-05-01T00:00:00.000")
	rule := TimeAfter(date)

	// Should pass - date is after
	if err := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); err != nil {
		t.Error("expected pass when date is after")
	}

	// Should fail - date is equal (strictly after)
	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); err == nil {
		t.Error("expected fail when date is equal")
	}
}

func TestDateAfterOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	date := p(globals.DateTimeLocalMilli, "2024-05-01T00:00:00.000")
	rule := TimeAfterOrEqual(date)

	// Should pass - date is after
	if err := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); err != nil {
		t.Error("expected pass")
	}
	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); err != nil {
		t.Error("expected pass")
	}

	// Should fail - date is before
	if err := rule.ValidationCallback(ctx, []string{"2024-04-01T00:00:00.000"}); err == nil {
		t.Error("expected fail")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected fail")
	}
}

func TestDateBefore(t *testing.T) {
	ctx := NewFieldContext()
	date := p(globals.DateTimeLocalMilli, "2024-05-01T00:00:00.000")
	rule := TimeBeforeOrEqual(date)

	// Should fail - equal
	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); err != nil {
		t.Error("expected pass when date is equal")
	}

	// Should fail - after
	if err := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); err == nil {
		t.Error("expected fail when date is after max")
	}

	// Should pass - before
	if err := rule.ValidationCallback(ctx, []string{"2024-01-02T00:00:00.000"}); err != nil {
		t.Error("expected fail when date is after max")
	}

	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected fail when date is after max")
	}
}

func TestDateBeforeOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	date := p(globals.DateTimeLocalMilli, "2024-05-01T00:00:00.000")
	rule := TimeBeforeOrEqual(date)

	// Should pass - equal
	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); err != nil {
		t.Error("expected pass when date is equal")
	}

	// Should fail - after
	if err := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); err == nil {
		t.Error("expected fail when date is after max")
	}
}

func TestDateEquals(t *testing.T) {
	ctx := NewFieldContext()
	date := p(globals.DateTimeLocalMilli, "2024-05-01T00:00:00.000")
	rule := TimeBeforeOrEqual(date)

	if err := rule.Validate(ctx, []string{"2024-05-01T00:00:00.000"}); err != nil {
		t.Error("expected pass when date is equal")
	}

	if err := rule.Validate(ctx, []string{"2025-05-01T00:00:00.000"}); err == nil {
		t.Error("expected fail when date is after max")
	}

	if err := rule.Validate(ctx, []string{"2025-01-01T00:00:00.000"}); err == nil {
		t.Error("expected fail when date is before max")
	}

	if err := rule.Validate(ctx, []string{""}); err != nil {
		t.Error("expected pass when date is empty")
	}

}

func TestTimeInDates(t *testing.T) {
	ctx := NewFieldContext()
	rule := TimeInDates([]time.Time{
		p(globals.DateTimeLocalMilli, "2024-05-01T09:30:00.000"),
		p(globals.DateTimeLocalMilli, "2024-05-03T00:00:00.000"),
	})

	if err := rule.ValidationCallback(ctx, []string{"2024-05-01T21:00:00.000"}); err != nil {
		t.Error("expected pass when value lands on an allowed date")
	}
	if err := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); err == nil {
		t.Error("expected fail when value lands outside allowed dates")
	}
	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Error("expected pass with empty values")
	}
}

func TestIncrements(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("HourIncrement", func(t *testing.T) {
		rule := HourIncrement(2)
		// 10:00 is divisible by 2
		if err := rule.ValidationCallback(ctx, []string{"2024-01-01T10:00:00.000"}); err != nil {
			t.Error("expected pass for hour 10 with increment 2")
		}
		// 11:00 is not
		if err := rule.ValidationCallback(ctx, []string{"2024-01-01T11:00:00.000"}); err == nil {
			t.Error("expected fail for hour 11 with increment 2")
		}
	})

	t.Run("MinuteIncrement", func(t *testing.T) {
		rule := MinuteIncrement(15)
		// 10:45 is divisible by 15
		if err := rule.ValidationCallback(ctx, []string{"2024-01-01T10:45:00.000"}); err != nil {
			t.Error("expected pass for 45 mins with increment 15")
		}
	})
}
