package rules

import (
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/globals"
	"github.com/iridiumgo/iridium/i18n"
)

func parseDateTime(ctx ctxRules.ICtxRule, value string) (time.Time, error) {
	if parser, ok := ctx.(ctxRules.IDateTimeStateParser); ok {
		return parser.ParseDateTimeState(value)
	}
	return time.Parse(globals.DateTimeLocalMilli, value)
}

// displayDateTime writes a date rule's bound for its message: as the field's
// wall-clock time when the context can say, without a zone name, and without
// a time of day at midnight or a date for a clock-only bound.
func displayDateTime(ctx ctxRules.ICtxRule, bound time.Time) string {
	if formatter, ok := ctx.(ctxRules.IDateTimeStateFormatter); ok {
		if state, err := formatter.FormatDateTimeState(bound); err == nil {
			if local, err := time.Parse(globals.DateTimeLocalMilli, state); err == nil {
				bound = local
			}
		}
	}
	clock := "15:04"
	if bound.Second() != 0 {
		clock = "15:04:05"
	}
	switch {
	case bound.Year() <= 1:
		return bound.Format(clock)
	case bound.Hour() == 0 && bound.Minute() == 0 && bound.Second() == 0:
		return bound.Format(time.DateOnly)
	default:
		return bound.Format(time.DateOnly + " " + clock)
	}
}

// fieldBound returns a rule's bound as the field holds its values, written
// and read back through the field's codec: a date-only field's bound becomes
// the date it is written with, at midnight UTC, and a time-only field's its
// clock on 0000-01-01, as MinDate and MaxDate compare them. Without a codec
// the bound is kept.
func fieldBound(ctx ctxRules.ICtxRule, bound time.Time) time.Time {
	formatter, formats := ctx.(ctxRules.IDateTimeStateFormatter)
	parser, parses := ctx.(ctxRules.IDateTimeStateParser)
	if !formats || !parses {
		return bound
	}
	state, err := formatter.FormatDateTimeState(bound)
	if err != nil || state == "" {
		return bound
	}
	held, err := parser.ParseDateTimeState(state)
	if err != nil {
		return bound
	}
	return held
}

func dateTimeMatches(ctx ctxRules.ICtxRule, value string, valid func(time.Time) bool) bool {
	parsed, err := parseDateTime(ctx, value)
	if err != nil {
		return false
	}
	return valid(parsed)
}

// DateTime fails if any non-empty value cannot be parsed as a datetime string (RFC3339 milli, no timezone).
func DateTime() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := parseDateTime(ctx, s); err != nil {
					return NewValidationError(i18n.T(ctx, "validation.datetime"))
				}
			}
			return nil
		},
	}
}

// DateTimeFn runs DateTime only when the callback returns true.
func DateTimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, DateTime()) }

// Date fails if any non-empty value cannot be parsed as a date (YYYY-MM-DD).
func Date() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if _, err := time.Parse("2006-01-02", s); err != nil {
					return NewValidationError(i18n.T(ctx, "validation.date"))
				}
			}
			return nil
		},
	}
}

// DateFn runs Date only when the callback returns true.
func DateFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Date()) }

// Time fails if any non-empty value is not a time of day: HH:MM, HH:MM:SS,
// or a clock the field reads from its own format (a time-only field posts
// 0001-01-01THH:MM:SS.000). A value with a date is not a time of day.
func Time() *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !isTimeOfDay(ctx, s) {
					return NewValidationError(i18n.T(ctx, "validation.time"))
				}
			}
			return nil
		},
	}
}

// isTimeOfDay reports whether value is a clock: written as one, or read by
// the field as one (on year 0 or 1, where time-only values live).
func isTimeOfDay(ctx ctxRules.ICtxRule, value string) bool {
	for _, layout := range []string{"15:04", "15:04:05"} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	parser, ok := ctx.(ctxRules.IDateTimeStateParser)
	if !ok {
		return false
	}
	parsed, err := parser.ParseDateTimeState(value)
	return err == nil && parsed.Year() <= 1
}

// TimeFn runs Time only when the callback returns true.
func TimeFn(fn func(ctx ctxRules.ICtxRule) bool) *Rule { return Conditional(fn, Time()) }

// TimeAfter fails if any non-empty value is not strictly after min. The date
// rules compare their bound as the field holds its values (see fieldBound):
// on a date-only field, as the calendar date the bound is written with.
func TimeAfter(min time.Time) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !dateTimeMatches(ctx, s, func(value time.Time) bool { return value.After(fieldBound(ctx, min)) }) {
					return NewValidationError(i18n.T(ctx, "validation.after", displayDateTime(ctx, min)))
				}
			}
			return nil
		},
	}
}

// TimeAfterFn is the dynamic variant of TimeAfter; resolves the minimum time per request.
func TimeAfterFn(fn func(ctx ctxRules.ICtxRule) (min time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			min, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeAfter(min).ValidationCallback(ctx, value)
		},
	}
}

// TimeAfterOrEqual fails if any non-empty value is before min.
func TimeAfterOrEqual(min time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !dateTimeMatches(ctx, s, func(value time.Time) bool { return !value.Before(fieldBound(ctx, min)) }) {
					return NewValidationError(i18n.T(ctx, "validation.after_or_equal", displayDateTime(ctx, min)))
				}
			}
			return nil
		},
	}
}

// TimeAfterOrEqualFn is the dynamic variant of TimeAfterOrEqual; resolves the minimum time per request.
func TimeAfterOrEqualFn(fn func(ctx ctxRules.ICtxRule) (min time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			min, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeAfterOrEqual(min).ValidationCallback(ctx, value)
		},
	}
}

// TimeBefore fails if any non-empty value is not strictly before max.
func TimeBefore(max time.Time) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !dateTimeMatches(ctx, s, func(value time.Time) bool { return value.Before(fieldBound(ctx, max)) }) {
					return NewValidationError(i18n.T(ctx, "validation.before", displayDateTime(ctx, max)))
				}
			}
			return nil
		},
	}
}

// TimeBeforeFn is the dynamic variant of TimeBefore; resolves the maximum time per request.
func TimeBeforeFn(fn func(ctx ctxRules.ICtxRule) (max time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			max, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeBefore(max).ValidationCallback(ctx, value)
		},
	}
}

// TimeBeforeOrEqual fails if any non-empty value is after max.
func TimeBeforeOrEqual(max time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !dateTimeMatches(ctx, s, func(value time.Time) bool { return !value.After(fieldBound(ctx, max)) }) {
					return NewValidationError(i18n.T(ctx, "validation.before_or_equal", displayDateTime(ctx, max)))
				}
			}
			return nil
		},
	}
}

// TimeBeforeOrEqualFn is the dynamic variant of TimeBeforeOrEqual; resolves the maximum time per request.
func TimeBeforeOrEqualFn(fn func(ctx ctxRules.ICtxRule) (max time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			max, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeBeforeOrEqual(max).ValidationCallback(ctx, value)
		},
	}
}

// TimeEquals fails if any non-empty value does not equal the exact time.
func TimeEquals(exact time.Time) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				if !dateTimeMatches(ctx, s, func(value time.Time) bool { return value.Equal(fieldBound(ctx, exact)) }) {
					return NewValidationError(i18n.T(ctx, "validation.date_equals", displayDateTime(ctx, exact)))
				}
			}
			return nil
		},
	}
}

// TimeEqualsFn is the dynamic variant of TimeEquals; resolves the exact time per request.
func TimeEqualsFn(fn func(ctx ctxRules.ICtxRule) (exact time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			exact, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeEquals(exact).ValidationCallback(ctx, value)
		},
	}
}

// TimeInDates fails if any non-empty datetime lands outside the allowed dates.
func TimeInDates(allowed []time.Time) *Rule {
	allowedDates := make(map[string]struct{}, len(allowed))
	allowedLabels := make([]string, 0, len(allowed))
	for _, date := range allowed {
		if date.IsZero() {
			continue
		}
		key := date.Format("2006-01-02")
		if _, exists := allowedDates[key]; exists {
			continue
		}
		allowedDates[key] = struct{}{}
		allowedLabels = append(allowedLabels, key)
	}

	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				parsed, err := parseDateTime(ctx, s)
				if err != nil {
					return NewValidationError(i18n.T(ctx, "validation.datetime"))
				}
				if _, ok := allowedDates[parsed.Format("2006-01-02")]; !ok {
					return NewValidationError(i18n.T(ctx, "validation.in", summarizeList(allowedLabels)))
				}
			}
			return nil
		},
	}
}

// TimeInDatesFn is the dynamic variant of TimeInDates.
func TimeInDatesFn(fn func(ctx ctxRules.ICtxRule) (allowed []time.Time, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			allowed, run := fn(ctx)
			if !run {
				return nil
			}
			return TimeInDates(allowed).ValidationCallback(ctx, value)
		},
	}
}

// HourIncrement fails if the hour component of the datetime is not a multiple of increment.
func HourIncrement(increment uint) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if increment == 0 || increment == 1 {
				return nil
			}
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := parseDateTime(ctx, s)
				if err != nil || uint(t.Hour())%increment != 0 {
					return NewValidationError(i18n.T(ctx, "validation.hour_increment", increment))
				}
			}
			return nil
		},
	}
}

// HourIncrementFn is the dynamic variant of HourIncrement; resolves the increment per request.
func HourIncrementFn(fn func(ctx ctxRules.ICtxRule) (increment uint, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			increment, run := fn(ctx)
			if !run {
				return nil
			}
			return HourIncrement(increment).ValidationCallback(ctx, value)
		},
	}
}

// MinuteIncrement fails if the minute component of the datetime is not a multiple of increment.
func MinuteIncrement(increment uint) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			if increment == 0 || increment == 1 {
				return nil
			}
			for _, s := range value {
				if s == "" {
					continue
				}
				t, err := parseDateTime(ctx, s)
				if err != nil || uint(t.Minute())%increment != 0 {
					return NewValidationError(i18n.T(ctx, "validation.minute_increment", increment))
				}
			}
			return nil
		},
	}
}

// MinuteIncrementFn is the dynamic variant of MinuteIncrement; resolves the increment per request.
func MinuteIncrementFn(fn func(ctx ctxRules.ICtxRule) (increment uint, run bool)) *Rule {
	return &Rule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			increment, run := fn(ctx)
			if !run {
				return nil
			}
			return MinuteIncrement(increment).ValidationCallback(ctx, value)
		},
	}
}
