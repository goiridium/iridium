package format

import (
	stdcontext "context"
	"strings"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/globals"
	"github.com/goiridium/iridium/i18n"
)

// The layouts of a date, and of a date and time, that the app gave none, in
// English. A language without its own in the catalogue is written with them.
const (
	DateLayout     = "2 Jan 2006"
	DateTimeLayout = "2 Jan 2006, 15:04"
)

// Dates is how a text column or a display field shows a time.
type Dates struct {
	// DateLayout is Go's time layout, or "" for a value that isn't shown as a
	// time.
	DateLayout string
	// DateOnlyBool shows the date without its time of day.
	DateOnlyBool bool
	// DateInLanguageBool writes the time the way the reader's language does.
	// The app gave no layout, and DateLayout is the English one.
	DateInLanguageBool bool
}

// AsDate shows a time as a date with the first of layouts, or the way the
// reader's language writes one.
func AsDate(layouts []string) Dates {
	return datesAs(layouts, Dates{DateLayout: DateLayout, DateOnlyBool: true})
}

// AsDateTime is AsDate with the time of day.
func AsDateTime(layouts []string) Dates {
	return datesAs(layouts, Dates{DateLayout: DateTimeLayout})
}

func datesAs(layouts []string, dates Dates) Dates {
	if len(layouts) == 0 || layouts[0] == "" {
		dates.DateInLanguageBool = true
		return dates
	}
	dates.DateLayout = layouts[0]
	return dates
}

// DateText writes a time from form state in the zone of ctx's app. A value that
// isn't a time, and the zero time, is returned as it is.
func (d Dates) DateText(ctx stdcontext.Context, value string) string {
	read, key := wallClock, "format.date_time"
	if d.DateOnlyBool {
		read, key = calendarDay, "format.date"
	}
	t, ok := read(value, config.From(ctx).GetLocation())
	if !ok {
		return value
	}
	if d.DateInLanguageBool {
		return inLanguage(ctx, t, key, d.DateLayout)
	}
	return t.Format(d.DateLayout)
}

// inLanguage writes t with the layout the catalogue of ctx's language has as
// key, its month names and the digits its numbers use.
func inLanguage(ctx stdcontext.Context, t time.Time, key, fallback string) string {
	layout := i18n.T(ctx, key)
	if layout == key {
		layout = fallback
	}
	return Digits(withMonthNames(ctx, t, layout), i18n.Locale(ctx))
}

// withMonthNames is t.Format(layout) with the month as the catalogue names it:
// Go has the English names only.
func withMonthNames(ctx stdcontext.Context, t time.Time, layout string) string {
	token, key := "January", "format.months"
	if !strings.Contains(layout, token) {
		token, key = "Jan", "format.months_short"
	}
	before, after, named := strings.Cut(layout, token)
	months := strings.Split(i18n.T(ctx, key), "|")
	if !named || len(months) != 12 {
		return t.Format(layout)
	}
	return t.Format(before) + months[t.Month()-1] + t.Format(after)
}

// wallClock reads a time from form state, in loc. Form state holds a time as
// wall-clock time in the app's zone (DateTimeLocalMilli) or as RFC 3339; a date
// alone is also read. The zero time is none.
func wallClock(value string, loc *time.Location) (time.Time, bool) {
	if loc == nil {
		loc = time.UTC
	}
	parsed, ok := parseTime(strings.TrimSpace(value), loc)
	if !ok || isZeroWallClock(parsed) {
		return time.Time{}, false
	}
	return parsed.In(loc), true
}

// calendarDay reads a date from form state. Iridium stores a date without a
// time at midnight UTC, so such a value is that UTC date: in a zone behind UTC
// its wall-clock time falls on the evening before. Any other time is on its
// date in loc.
func calendarDay(value string, loc *time.Location) (time.Time, bool) {
	t, ok := wallClock(value, loc)
	if utc := t.UTC(); ok && utc.Hour() == 0 && utc.Minute() == 0 && utc.Second() == 0 && utc.Nanosecond() == 0 {
		return utc, true
	}
	return t, ok
}

func parseTime(value string, loc *time.Location) (time.Time, bool) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed, true
	}
	for _, layout := range []string{globals.DateTimeLocalMilli, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04", time.DateOnly} {
		if parsed, err := time.ParseInLocation(layout, value, loc); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// isZeroWallClock reports whether t reads as Go's zero time, 0001-01-01
// 00:00:00, in its own zone: a zero time written as wall-clock time and read
// back in a zone other than UTC isn't time.Time's zero.
func isZeroWallClock(t time.Time) bool {
	if t.IsZero() {
		return true
	}
	y, m, d := t.Date()
	return y == 1 && m == time.January && d == 1 && t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0
}
