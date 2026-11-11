package form_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
)

// The form state wrote instants in RFC 3339, whose offsets have whole
// minutes: Toronto's offset before 1895 (-5:17:32, local mean time) lost its
// seconds, so a date and time from then moved by 32 seconds on every trip
// through the state. Such an instant is now written in UTC, and the value
// saved and shown again is the one entered.
func TestDateTimeBeforeStandardTimeKeepsItsSeconds(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			store := scheduleStores(t, scheduleModel{})["slice driver"]
			opens := []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime().ShowSeconds().Timezone("America/Toronto"),
			}
			editSchedule(t, store.driver, opens, url.Values{"Opens": {"1890-01-01T12:00:00.000"}})
			want := time.Date(1890, 1, 1, 12, 0, 0, 0, toronto)
			if saved := store.read().Opens; !saved.Equal(want) {
				t.Fatalf("saved %v, want %v", saved.In(toronto), want)
			}
			if shown := editSchedule(t, store.driver, opens, nil)["Opens"]; shown != "1890-01-01T12:00:00.000" {
				t.Fatalf("the reloaded field shows %q, want 1890-01-01T12:00:00.000", shown)
			}
		})
	}
}
