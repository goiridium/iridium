package form_test

import (
	"context"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/form"
)

// The form codec wrote and read times in the package-level config's zone,
// whichever app it ran for. Each app's model times are written, and read
// back, in its own TimeZone.
func TestEachAppWritesTimesInItsOwnZone(t *testing.T) {
	instant := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for zone, want := range map[string]string{
		"America/Toronto": "2026-03-01T07:00:00.000",
		"Asia/Tokyo":      "2026-03-01T21:00:00.000",
	} {
		location, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		cfg := config.New()
		cfg.TimeZone = location
		ctx := config.NewContext(context.Background(), cfg)

		values, err := form.ParseTypeToValues(ctx, &TestStruct{BirthDate: instant})
		if err != nil {
			t.Fatal(err)
		}
		if got := values.Get("BirthDate"); got != want {
			t.Errorf("an app in %s writes %q, want %q", zone, got, want)
		}
		decoded, err := form.FormValuesToType[TestStruct](ctx, values)
		if err != nil {
			t.Fatal(err)
		}
		if !decoded.BirthDate.Equal(instant) {
			t.Errorf("an app in %s reads %q back as %v, want %v", zone, want, decoded.BirthDate, instant)
		}
	}
}
