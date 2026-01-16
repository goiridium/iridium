package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// After validates that each non-empty value parses and is strictly after the given min date.
func DateAfter(layout, min string) Rule {
	tm, _ := time.Parse(layout, min)
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(layout, s)
				if err != nil || !t.After(tm) {
					return false, i18n.T("validation.after", min)
				}
			}
			return true, ""
		},
	}
}

// AfterOrEqual validates that each non-empty value parses and is >= the given min date.
func DateAfterOrEqual(layout, min string) Rule {
	tm, _ := time.Parse(layout, min)
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(layout, s)
				if err != nil || t.Before(tm) {
					return false, i18n.T("validation.after_or_equal", min)
				}
			}
			return true, ""
		},
	}
}

// Before validates that each non-empty value parses and is strictly before the given max date.
func DateBefore(layout, max string) Rule {
	tm, _ := time.Parse(layout, max)
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(layout, s)
				if err != nil || !t.Before(tm) {
					return false, i18n.T("validation.before", max)
				}
			}
			return true, ""
		},
	}
}

// BeforeOrEqual validates that each non-empty value parses and is <= the given max date.
func DateBeforeOrEqual(layout, max string) Rule {
	tm, _ := time.Parse(layout, max)
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(layout, s)
				if err != nil || t.After(tm) {
					return false, i18n.T("validation.before_or_equal", max)
				}
			}
			return true, ""
		},
	}
}

// DateEquals validates that each non-empty value parses and equals the given exact date.
func DateEquals(layout, exact string) Rule {
	tm, _ := time.Parse(layout, exact)
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(layout, s)
				if err != nil || !t.Equal(tm) {
					return false, i18n.T("validation.date_equals", exact)
				}
			}
			return true, ""
		},
	}
}
