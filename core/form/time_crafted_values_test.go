package form_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
)

// A date-only or time-only field's validation read a value written like a
// kept local-mean-time instant ("…-05:17:32") while the browser codec
// refused it, so posting one passed validation with an invalid state and
// the save answered 500. Whatever a client posts to a time field, the save
// is accepted with the value in the field's own form, or refused with 422.
func TestCraftedTimeValuesAreAcceptedOrRefusedNeverAnError(t *testing.T) {
	stored := time.Date(2026, 9, 22, 13, 5, 56, 0, time.UTC)
	fields := []struct {
		name   string
		schema []field.IFormFieldResolvable[scheduleModel]
		path   string
		read   func(scheduleModel) time.Time
		// ownForm reports whether a saved value is in the field's own form.
		ownForm func(time.Time) bool
	}{
		{
			name: "date-only",
			schema: []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime(),
				components.NewTimeResolvable[scheduleModel, time.Time]("Day"),
			},
			path: "Day", read: func(m scheduleModel) time.Time { return m.Day },
			ownForm: func(saved time.Time) bool { return saved.IsZero() || saved.Equal(calendarDateUTC(saved)) },
		},
		{
			name: "time-only",
			schema: []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime().HideCalendar(),
				components.NewTimeResolvable[scheduleModel, time.Time]("Day"),
			},
			path: "Opens", read: func(m scheduleModel) time.Time { return m.Opens },
			ownForm: func(saved time.Time) bool { return saved.IsZero() || saved.Year() == 0 },
		},
		{
			name: "date and time",
			schema: []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime(),
				components.NewTimeResolvable[scheduleModel, time.Time]("Day"),
			},
			path: "Opens", read: func(m scheduleModel) time.Time { return m.Opens },
			ownForm: func(time.Time) bool { return true },
		},
	}
	values := []string{
		"1890-01-01T12:00:00-05:17:32",
		"1890-01-01T12:00:00.5-05:17:32",
		"2026-09-22T13:05:56Z",
		"2026-09-22T13:05:56+05:30",
		"2026-09-22T13:05:56.000",
		"0001-01-01T10:30:00.000",
		"0000-01-01T10:30:00-04:00",
		"2026-02-30T00:00:00.000",
		"2026-09-22T25:00:00.000",
		"99999-01-01T00:00:00.000",
		"2026-09-22",
		"10:30",
		"not a date",
		"",
	}
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			for _, f := range fields {
				for _, value := range values {
					t.Run(f.name+" "+value, func(t *testing.T) {
						store := scheduleStores(t, scheduleModel{Day: stored, Opens: stored})["slice driver"]
						_, status, body := saveSchedule(t, store.driver, f.schema, url.Values{f.path: {value}})
						switch status {
						case http.StatusOK:
							if saved := f.read(store.read()); !f.ownForm(saved) {
								t.Fatalf("accepted and stored %v, which isn't in the field's own form", saved)
							}
						case http.StatusUnprocessableEntity:
						default:
							t.Fatalf("status %d %q, want 200 or 422", status, body)
						}
					})
				}
			}
		})
	}

	// The kept layout is a date or a clock like any other.
	pinAppZone(t, "UTC")
	for _, f := range fields[:2] {
		store := scheduleStores(t, scheduleModel{Day: stored, Opens: stored})["slice driver"]
		editSchedule(t, store.driver, f.schema, url.Values{f.path: {"1890-01-01T12:00:00-05:17:32"}})
		saved := f.read(store.read())
		if f.path == "Day" && !saved.Equal(time.Date(1890, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Errorf("date-only: stored %v, want 1890-01-01 at midnight UTC", saved)
		}
		if f.path == "Opens" && (saved.Year() != 0 || saved.Format("15:04:05") != "12:00:00") {
			t.Errorf("time-only: stored %v, want 12:00 on year 0", saved)
		}
	}
}

func calendarDateUTC(t time.Time) time.Time {
	year, month, day := t.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
