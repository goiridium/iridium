package format

import (
	"strings"
	"time"

	"github.com/goiridium/iridium/core/globals"
)

// Time formats a time value from form state with layout in loc. Form state
// holds a time as wall-clock time in the app's zone (DateTimeLocalMilli) or
// as RFC 3339; a date alone is also read. Anything else, and the zero time,
// is returned as it is.
func Time(value, layout string, loc *time.Location) string {
	trimmed := strings.TrimSpace(value)
	if loc == nil {
		loc = time.UTC
	}
	parsed, ok := parseTime(trimmed, loc)
	if !ok || isZeroWallClock(parsed) {
		return value
	}
	return parsed.In(loc).Format(layout)
}

// Date formats a date from form state with layout. Iridium stores a date
// without a time at midnight UTC, so such a value is shown as that UTC date:
// in a zone behind UTC its wall-clock time falls on the evening before. Any
// other time is shown on its date in loc.
func Date(value, layout string, loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}
	parsed, ok := parseTime(strings.TrimSpace(value), loc)
	if !ok || isZeroWallClock(parsed) {
		return value
	}
	if utc := parsed.UTC(); utc.Hour() == 0 && utc.Minute() == 0 && utc.Second() == 0 && utc.Nanosecond() == 0 {
		return utc.Format(layout)
	}
	return parsed.In(loc).Format(layout)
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
