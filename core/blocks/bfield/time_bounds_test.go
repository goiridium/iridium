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
		hasTime  bool
		location *time.Location
		want     string
	}{
		"date and time, field in Toronto": {hasTime: true, location: toronto, want: "2026-02-28"},
		"date and time, app in Toronto":   {hasTime: true, want: "2026-02-28"},
		"date and time, field in UTC":     {hasTime: true, location: time.UTC, want: "2026-03-01"},
		"date only, field in Toronto":     {location: toronto, want: "2026-03-01"},
	} {
		t.Run(name, func(t *testing.T) {
			block := NewTimeBlock()
			block.HasTimeBool = tc.hasTime
			block.LocationPtr = tc.location
			block.MinDateT, block.MaxDateT = &bound, &bound
			block.WhitelistDatesT = []time.Time{bound}
			got := block.GetCustomConfig()
			if got["minDate"] != tc.want || got["maxDate"] != tc.want || !reflect.DeepEqual(got["enable"], []string{tc.want}) {
				t.Errorf("minDate %v, maxDate %v, enable %v; want %s for each", got["minDate"], got["maxDate"], got["enable"], tc.want)
			}
		})
	}
}
