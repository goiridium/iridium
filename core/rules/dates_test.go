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

func TestDateFamily(t *testing.T) {
	ctx := NewFieldContext() // Assuming this exists in your test utils

	// Testing Date() - uses "2006-01-02"
	if ok, _ := Date().ValidationCallback(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("date pass")
	}

	// Testing DateAfter - uses globals.RFC3339MilliNoZ
	min := p(globals.RFC3339MilliNoZ, "2024-01-01T00:00:00.000")
	val := []string{"2024-06-01T00:00:00.000"}
	if ok, _ := DateAfter(min).ValidationCallback(ctx, val); !ok {
		t.Fatal("after pass")
	}

	// Testing DateAfterOrEqual
	if ok, _ := DateAfterOrEqual(min).ValidationCallback(ctx, []string{"2024-01-01T00:00:00.000"}); !ok {
		t.Fatal("after_or_equal pass")
	}
}

func TestDate(t *testing.T) {
	ctx := NewFieldContext()
	rule := Date()

	// Should pass - valid date
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-01"}); !ok {
		t.Error("expected pass with valid date")
	}

	// Should fail - invalid date format (Date rule expects 2006-01-02)
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-01T10:00:00"}); ok {
		t.Error("expected fail with RFC format in simple Date rule")
	}

	// Should pass - empty values skipped (per your implementation "continue" logic)
	if ok, _ := rule.ValidationCallback(ctx, []string{""}); !ok {
		t.Error("expected pass with empty values")
	}
}

func TestDateAfter(t *testing.T) {
	ctx := NewFieldContext()
	min := p(globals.RFC3339MilliNoZ, "2024-05-01T00:00:00.000")
	rule := DateAfter(min)

	// Should pass - date is after
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); !ok {
		t.Error("expected pass when date is after")
	}

	// Should fail - date is equal (strictly after)
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); ok {
		t.Error("expected fail when date is equal")
	}
}

func TestDateBeforeOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	max := p(globals.RFC3339MilliNoZ, "2024-05-01T00:00:00.000")
	rule := DateBeforeOrEqual(max)

	// Should pass - equal
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-01T00:00:00.000"}); !ok {
		t.Error("expected pass when date is equal")
	}

	// Should fail - after
	if ok, _ := rule.ValidationCallback(ctx, []string{"2024-05-02T00:00:00.000"}); ok {
		t.Error("expected fail when date is after max")
	}
}

func TestIncrements(t *testing.T) {
	ctx := NewFieldContext()

	t.Run("HourIncrement", func(t *testing.T) {
		rule := HourIncrement(2)
		// 10:00 is divisible by 2
		if ok, _ := rule.ValidationCallback(ctx, []string{"2024-01-01T10:00:00.000"}); !ok {
			t.Error("expected pass for hour 10 with increment 2")
		}
		// 11:00 is not
		if ok, _ := rule.ValidationCallback(ctx, []string{"2024-01-01T11:00:00.000"}); ok {
			t.Error("expected fail for hour 11 with increment 2")
		}
	})

	t.Run("MinuteIncrement", func(t *testing.T) {
		rule := MinuteIncrement(15)
		// 10:45 is divisible by 15
		if ok, _ := rule.ValidationCallback(ctx, []string{"2024-01-01T10:45:00.000"}); !ok {
			t.Error("expected pass for 45 mins with increment 15")
		}
	})
}
