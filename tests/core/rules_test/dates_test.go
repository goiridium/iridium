package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

const layout = "2006-01-02"

func TestDateFamily(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.DateFormat[TestStruct](layout)(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("date pass")
	}
	if ok, _ := rules.After[TestStruct](layout, "2024-01-01")(ctx, []string{"2024-06-01"}); !ok {
		t.Fatal("after pass")
	}
	if ok, _ := rules.AfterOrEqual[TestStruct](layout, "2024-01-01")(ctx, []string{"2024-01-01"}); !ok {
		t.Fatal("after_or_equal pass")
	}
	if ok, _ := rules.Before[TestStruct](layout, "2024-12-31")(ctx, []string{"2024-01-01"}); !ok {
		t.Fatal("before pass")
	}
	if ok, _ := rules.BeforeOrEqual[TestStruct](layout, "2024-01-01")(ctx, []string{"2024-01-01"}); !ok {
		t.Fatal("before_or_equal pass")
	}
	if ok, _ := rules.DateEquals[TestStruct](layout, "2024-05-01")(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("date_equals pass")
	}

	ctxWithDate := NewFieldContextWithData(map[string][]string{"other": {"2024-05-01"}})
	if ok, _ := rules.DifferentDateField[TestStruct]("other", layout)(ctxWithDate, []string{"2024-05-02"}); !ok {
		t.Fatal("different_date pass")
	}

	if ok, _ := rules.Timezone[TestStruct]()(ctx, []string{"UTC"}); !ok {
		t.Fatal("timezone pass")
	}
}

func TestDateFormat(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.DateFormat[TestStruct](layout)

	// Should pass - valid date
	if ok, _ := cb(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("expected pass with valid date")
	}

	// Should fail - invalid date format
	if ok, _ := cb(ctx, []string{"05/01/2024"}); ok {
		t.Fatal("expected fail with invalid date format")
	}

	// Should pass - empty values skipped
	if ok, _ := cb(ctx, []string{"2024-05-01", "", "2024-06-01"}); !ok {
		t.Fatal("expected pass with empty values")
	}
}

func TestAfter(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.After[TestStruct](layout, "2024-05-01")

	// Should pass - date is after
	if ok, _ := cb(ctx, []string{"2024-05-02"}); !ok {
		t.Fatal("expected pass when date is after")
	}

	// Should fail - date is before
	if ok, _ := cb(ctx, []string{"2024-04-30"}); ok {
		t.Fatal("expected fail when date is before")
	}

	// Should fail - date is equal (not strictly after)
	if ok, _ := cb(ctx, []string{"2024-05-01"}); ok {
		t.Fatal("expected fail when date is equal")
	}
}

func TestAfterOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.AfterOrEqual[TestStruct](layout, "2024-05-01")

	// Should pass - date is after
	if ok, _ := cb(ctx, []string{"2024-05-02"}); !ok {
		t.Fatal("expected pass when date is after")
	}

	// Should pass - date is equal
	if ok, _ := cb(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("expected pass when date is equal")
	}

	// Should fail - date is before
	if ok, _ := cb(ctx, []string{"2024-04-30"}); ok {
		t.Fatal("expected fail when date is before")
	}
}

func TestBefore(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Before[TestStruct](layout, "2024-05-01")

	// Should pass - date is before
	if ok, _ := cb(ctx, []string{"2024-04-30"}); !ok {
		t.Fatal("expected pass when date is before")
	}

	// Should fail - date is after
	if ok, _ := cb(ctx, []string{"2024-05-02"}); ok {
		t.Fatal("expected fail when date is after")
	}

	// Should fail - date is equal (not strictly before)
	if ok, _ := cb(ctx, []string{"2024-05-01"}); ok {
		t.Fatal("expected fail when date is equal")
	}
}

func TestBeforeOrEqual(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.BeforeOrEqual[TestStruct](layout, "2024-05-01")

	// Should pass - date is before
	if ok, _ := cb(ctx, []string{"2024-04-30"}); !ok {
		t.Fatal("expected pass when date is before")
	}

	// Should pass - date is equal
	if ok, _ := cb(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("expected pass when date is equal")
	}

	// Should fail - date is after
	if ok, _ := cb(ctx, []string{"2024-05-02"}); ok {
		t.Fatal("expected fail when date is after")
	}
}

func TestDateEquals(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.DateEquals[TestStruct](layout, "2024-05-01")

	// Should pass - date is equal
	if ok, _ := cb(ctx, []string{"2024-05-01"}); !ok {
		t.Fatal("expected pass when date is equal")
	}

	// Should fail - date is different
	if ok, _ := cb(ctx, []string{"2024-05-02"}); ok {
		t.Fatal("expected fail when date is different")
	}
}

func TestDifferentDateField(t *testing.T) {
	ctxWithDate := NewFieldContextWithData(map[string][]string{"other_date": {"2024-05-01"}})
	cb := rules.DifferentDateField[TestStruct]("other_date", layout)

	// Should pass - dates are different
	if ok, _ := cb(ctxWithDate, []string{"2024-05-02"}); !ok {
		t.Fatal("expected pass when dates are different")
	}

	// Should fail - dates are the same
	if ok, _ := cb(ctxWithDate, []string{"2024-05-01"}); ok {
		t.Fatal("expected fail when dates are the same")
	}

	// Empty values should be skipped
	if ok, _ := cb(ctxWithDate, []string{""}); !ok {
		t.Fatal("expected pass with empty value")
	}
}

func TestTimezone(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Timezone[TestStruct]()

	// Should pass - valid timezones
	if ok, _ := cb(ctx, []string{"UTC"}); !ok {
		t.Fatal("expected pass with UTC")
	}

	if ok, _ := cb(ctx, []string{"America/New_York"}); !ok {
		t.Fatal("expected pass with America/New_York")
	}

	if ok, _ := cb(ctx, []string{"Europe/London"}); !ok {
		t.Fatal("expected pass with Europe/London")
	}

	// Should fail - invalid timezone
	if ok, _ := cb(ctx, []string{"InvalidTimezone"}); ok {
		t.Fatal("expected fail with invalid timezone")
	}

	// Should pass - empty values skipped
	if ok, _ := cb(ctx, []string{"UTC", "", "America/New_York"}); !ok {
		t.Fatal("expected pass with empty values")
	}
}
