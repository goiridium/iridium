package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/globals"
	"github.com/iridiumgo/iridium/i18n"
)

// DateTime fails if any non-empty value cannot be parsed as a datetime string (RFC3339 milli, no timezone).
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

// DateTimeFn runs DateTime only when the callback returns true.
func DateTimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, DateTime()) }

// Date fails if any non-empty value cannot be parsed as a date (YYYY-MM-DD).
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

// DateFn runs Date only when the callback returns true.
func DateFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Date()) }

// Time fails if any non-empty value cannot be parsed as a time (HH:MM:SS).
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

// TimeFn runs Time only when the callback returns true.
func TimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Time()) }

// TimeAfter fails if any non-empty value is not strictly after min.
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

// TimeAfterFn is the dynamic variant of TimeAfter; resolves the minimum time per request.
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

// TimeAfterOrEqual fails if any non-empty value is before min.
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

// TimeAfterOrEqualFn is the dynamic variant of TimeAfterOrEqual; resolves the minimum time per request.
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

// TimeBefore fails if any non-empty value is not strictly before max.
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

// TimeBeforeFn is the dynamic variant of TimeBefore; resolves the maximum time per request.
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

// TimeBeforeOrEqual fails if any non-empty value is after max.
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

// TimeBeforeOrEqualFn is the dynamic variant of TimeBeforeOrEqual; resolves the maximum time per request.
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

// TimeEquals fails if any non-empty value does not equal the exact time.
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

// TimeEqualsFn is the dynamic variant of TimeEquals; resolves the exact time per request.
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

// HourIncrement fails if the hour component of the datetime is not a multiple of increment.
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

// HourIncrementFn is the dynamic variant of HourIncrement; resolves the increment per request.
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

// MinuteIncrement fails if the minute component of the datetime is not a multiple of increment.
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

// MinuteIncrementFn is the dynamic variant of MinuteIncrement; resolves the increment per request.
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
