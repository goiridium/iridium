package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// DateFormat validates that each non-empty value parses using the provided time layout.
// Example layout for YEAR-MONTH-DATE: "2006-01-02".
func DateFormat[M core.Model](layout string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if _, err := time.Parse(layout, s); err != nil {
				return false, "Invalid date"
			}
		}
		return true, ""
	}
}

// After validates that each non-empty value parses and is strictly after the given min date (parsed with layout).
func After[M core.Model](layout, min string) ValidationCallback[M] {
	tm, _ := time.Parse(layout, min)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || !t.After(tm) {
				return false, "Must be after " + min
			}
		}
		return true, ""
	}
}

// AfterOrEqual validates that each non-empty value parses and is >= the given min date (parsed with layout).
func AfterOrEqual[M core.Model](layout, min string) ValidationCallback[M] {
	tm, _ := time.Parse(layout, min)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || t.Before(tm) {
				return false, "Must be after or equal " + min
			}
		}
		return true, ""
	}
}

// Before validates that each non-empty value parses and is strictly before the given max date (parsed with layout).
func Before[M core.Model](layout, max string) ValidationCallback[M] {
	tm, _ := time.Parse(layout, max)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || !t.Before(tm) {
				return false, "Must be before " + max
			}
		}
		return true, ""
	}
}

// BeforeOrEqual validates that each non-empty value parses and is <= the given max date (parsed with layout).
func BeforeOrEqual[M core.Model](layout, max string) ValidationCallback[M] {
	tm, _ := time.Parse(layout, max)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || t.After(tm) {
				return false, "Must be before or equal " + max
			}
		}
		return true, ""
	}
}

// DateEquals validates that each non-empty value parses and equals the given exact date (parsed with layout).
func DateEquals[M core.Model](layout, exact string) ValidationCallback[M] {
	tm, _ := time.Parse(layout, exact)
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || !t.Equal(tm) {
				return false, "Must equal " + exact
			}
		}
		return true, ""
	}
}

// DifferentDateField validates that each non-empty value parses and is not equal to the date in another field.
// The other field's first value is parsed using the same layout.
func DifferentDateField[M core.Model](other string, layout string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		ov, _ := ctx.GetArr(other)
		ref := time.Time{}
		if len(ov) > 0 {
			ref, _ = time.Parse(layout, ov[0])
		}
		for _, s := range v {
			if s == "" {
				continue
			}
			t, err := time.Parse(layout, s)
			if err != nil || t.Equal(ref) {
				return false, "Date must differ from " + other
			}
		}
		return true, ""
	}
}

// Timezone validates that each non-empty value is a valid IANA time zone name (loadable via time.LoadLocation).
func Timezone[M core.Model]() ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if _, err := time.LoadLocation(s); err != nil {
				return false, "Invalid timezone"
			}
		}
		return true, ""
	}
}
