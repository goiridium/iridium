package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/i18n"
)

// After validates that each non-empty value parses and is strictly after the given min date.
func DateAfter[M core.Model](layout, min string) *Rule[M] {
	tm, _ := time.Parse(layout, min)
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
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
func DateAfterOrEqual[M core.Model](layout, min string) *Rule[M] {
	tm, _ := time.Parse(layout, min)
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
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
func DateBefore[M core.Model](layout, max string) *Rule[M] {
	tm, _ := time.Parse(layout, max)
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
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
func DateBeforeOrEqual[M core.Model](layout, max string) *Rule[M] {
	tm, _ := time.Parse(layout, max)
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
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
func DateEquals[M core.Model](layout, exact string) *Rule[M] {
	tm, _ := time.Parse(layout, exact)
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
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
