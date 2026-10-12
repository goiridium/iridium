package bfield

import (
	"reflect"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
)

// The picker's minDate, maxDate and enable were written in each bound's own
// location, while the server compares a date and time field's values as
// instants in the field's location: a bound at 02:00 UTC on 1 March is still
// 28 February in Toronto, so the picker and the server disagreed about the
// boundary day. A date and time field's bounds now take the field's location,
// or the app's when it has none (a table filter); a date-only field keeps
// each bound's written date, as its rule does.
func TestTimeBlockBoundsUseTheFieldsLocation(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	original := config.Config.TimeZone
	config.Config.TimeZone = toronto
	t.Cleanup(func() { config.Config.TimeZone = original })

	bound := time.Date(2026, 3, 1, 2, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		hasTime     bool
		location    *time.Location
		day, bounds string
	}{
		"date and time, field in Toronto": {hasTime: true, location: toronto, day: "2026-02-28", bounds: "2026-02-28 21:00"},
		"date and time, app in Toronto":   {hasTime: true, day: "2026-02-28", bounds: "2026-02-28 21:00"},
		"date and time, field in UTC":     {hasTime: true, location: time.UTC, day: "2026-03-01", bounds: "2026-03-01 02:00"},
		"date only, field in Toronto":     {location: toronto, day: "2026-03-01", bounds: "2026-03-01"},
	} {
		t.Run(name, func(t *testing.T) {
			block := NewTimeBlock()
			block.HasTimeBool = tc.hasTime
			block.LocationPtr = tc.location
			block.MinDateT, block.MaxDateT = &bound, &bound
			block.WhitelistDatesT = []time.Time{bound}
			got := block.GetCustomConfig()
			if got["minDate"] != tc.bounds || got["maxDate"] != tc.bounds || !reflect.DeepEqual(got["enable"], []string{tc.day}) {
				t.Errorf("minDate %v, maxDate %v, enable %v; want bounds %s and day %s", got["minDate"], got["maxDate"], got["enable"], tc.bounds, tc.day)
			}
		})
	}
}

// A date and time field's MinDate reached the picker as a day only, so with
// ShowTime().MinDate(time.Now()) the picker offered 00:01 today and the
// server refused it ("Must be after or equal to 2026-10-11 23:17:42"). The
// picker gets the bound's time too, rounded inward to what it can pick: the
// next minute for a minimum, the minute before for a maximum (seconds when
// the picker shows them).
func TestADateAndTimePickerKeepsTheBoundsTime(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	min := time.Date(2026, 10, 12, 3, 17, 42, 0, time.UTC) // 23:17:42 on the 11th in Toronto
	max := time.Date(2026, 10, 20, 16, 30, 59, 0, toronto)
	for name, tc := range map[string]struct {
		seconds  bool
		min, max string
	}{
		"minutes": {min: "2026-10-11 23:18", max: "2026-10-20 16:30"},
		"seconds": {seconds: true, min: "2026-10-11 23:17:42", max: "2026-10-20 16:30:59"},
	} {
		block := NewTimeBlock()
		block.HasTimeBool, block.HasSecondsBool, block.LocationPtr = true, tc.seconds, toronto
		block.MinDateT, block.MaxDateT = &min, &max
		got := block.GetCustomConfig()
		if got["minDate"] != tc.min || got["maxDate"] != tc.max {
			t.Errorf("%s: minDate %v, maxDate %v; want %s and %s", name, got["minDate"], got["maxDate"], tc.min, tc.max)
		}
	}
}
