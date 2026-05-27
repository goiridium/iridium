package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/globals"
	"github.com/iridiumgo/iridium/i18n"
)

func DateTime() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := time.Parse(globals.RFC3339MilliNoZ, s); err != nil {
					return false, w(i18n.T("validation.datetime"))
				}
			}
			return true, []string{}
		},
	}
}

func Date() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := time.Parse("2006-01-02", s); err != nil {
					return false, w(i18n.T("validation.date"))
				}
			}
			return true, []string{}
		},
	}
}

func Time() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := time.Parse("15:04:05", s); err != nil {
					return false, w(i18n.T("validation.time"))
				}
			}
			return true, []string{}
		},
	}
}

// After validates that each non-empty value parses and is strictly after the given min date.
func TimeAfter(min time.Time) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || !t.After(min) {
					return false, w(i18n.T("validation.after", min))
				}
			}
			return true, []string{}
		},
	}
}

// AfterOrEqual validates that each non-empty value parses and is >= the given min date.
func TimeAfterOrEqual(min time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || t.Before(min) {
					return false, w(i18n.T("validation.after_or_equal", min))
				}
			}
			return true, []string{}
		},
	}
}

// Before validates that each non-empty value parses and is strictly before the given max date.
func TimeBefore(max time.Time) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || !t.Before(max) {
					return false, w(i18n.T("validation.before", max))
				}
			}
			return true, []string{}
		},
	}
}

// BeforeOrEqual validates that each non-empty value parses and is <= the given max date.
func TimeBeforeOrEqual(max time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || t.After(max) {
					return false, w(i18n.T("validation.before_or_equal", max))
				}
			}
			return true, []string{}
		},
	}
}

// TimeEquals validates that each non-empty value parses and equals the given exact date.
func TimeEquals(exact time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || !t.Equal(exact) {
					return false, w(i18n.T("validation.date_equals", exact))
				}
			}
			return true, []string{}
		},
	}
}

// HourIncrement validates that the hour of the time is a multiple of the given increment.
func HourIncrement(increment uint) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if increment == 0 || increment == 1 {
				return true, []string{}
			}
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || uint(t.Hour())%increment != 0 {
					return false, w(i18n.T("validation.hour_increment", increment))
				}
			}
			return true, []string{}
		},
	}
}

// MinuteIncrement validates that the minute of the time is a multiple of the given increment.
func MinuteIncrement(increment uint) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			if increment == 0 || increment == 1 {
				return true, []string{}
			}
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := time.Parse(globals.RFC3339MilliNoZ, s)
				if err != nil || uint(t.Minute())%increment != 0 {
					return false, w(i18n.T("validation.minute_increment", increment))
				}
			}
			return true, []string{}
		},
	}
}

// --- Fn (dynamic) variants ---

// DateTimeFn runs DateTime only when the callback returns true.
func DateTimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, DateTime()) }

// DateFn runs Date only when the callback returns true.
func DateFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Date()) }

// TimeFn runs Time only when the callback returns true.
func TimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Time()) }

// TimeAfterFn is the dynamic variant of TimeAfter.
func TimeAfterFn(fn func(ctx ctxRules.ICtxRule) (min time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return TimeAfter(min).ValidationCallback(ctx, value)
		},
	}
}

// TimeAfterOrEqualFn is the dynamic variant of TimeAfterOrEqual.
func TimeAfterOrEqualFn(fn func(ctx ctxRules.ICtxRule) (min time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			min, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return TimeAfterOrEqual(min).ValidationCallback(ctx, value)
		},
	}
}

// TimeBeforeFn is the dynamic variant of TimeBefore.
func TimeBeforeFn(fn func(ctx ctxRules.ICtxRule) (max time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return TimeBefore(max).ValidationCallback(ctx, value)
		},
	}
}

// TimeBeforeOrEqualFn is the dynamic variant of TimeBeforeOrEqual.
func TimeBeforeOrEqualFn(fn func(ctx ctxRules.ICtxRule) (max time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			max, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return TimeBeforeOrEqual(max).ValidationCallback(ctx, value)
		},
	}
}

// TimeEqualsFn is the dynamic variant of TimeEquals.
func TimeEqualsFn(fn func(ctx ctxRules.ICtxRule) (exact time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			exact, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return TimeEquals(exact).ValidationCallback(ctx, value)
		},
	}
}

// HourIncrementFn is the dynamic variant of HourIncrement.
func HourIncrementFn(fn func(ctx ctxRules.ICtxRule) (increment uint, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			increment, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return HourIncrement(increment).ValidationCallback(ctx, value)
		},
	}
}

// MinuteIncrementFn is the dynamic variant of MinuteIncrement.
func MinuteIncrementFn(fn func(ctx ctxRules.ICtxRule) (increment uint, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			increment, run := fn(ctx)
			if !run {
				return true, []string{}
			}
			return MinuteIncrement(increment).ValidationCallback(ctx, value)
		},
	}
}
