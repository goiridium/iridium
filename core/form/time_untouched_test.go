package form_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
)

// A date-only field stored the calendar date of whatever it loaded, so a
// save that left the field alone rewrote a stored 13:05:56 to midnight UTC;
// a time-only field likewise moved a stored timestamp to 0000-01-01. A
// stored value nobody changed is now stored again as it was, a date the user
// picks again is no change either, and a new date or clock is written in the
// field's own form.
func TestUntouchedDateAndTimeOnlyFieldsKeepTheStoredValue(t *testing.T) {
	stored := time.Date(2026, 9, 22, 13, 5, 56, 0, time.UTC)
	type step struct {
		name  string
		post  url.Values
		check func(saved time.Time) bool
		want  string
	}
	kept := func(saved time.Time) bool { return saved.Equal(stored) }
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			// A time-only field shows a stored timestamp's clock in the app's
			// zone, where the model's times are read.
			location, _ := time.LoadLocation(zone)
			shownClock := "0001-01-01T" + stored.In(location).Format("15:04:05") + ".000"

			dateOnly := func(disabled bool) []field.IFormFieldResolvable[scheduleModel] {
				day := components.NewTimeResolvable[scheduleModel, time.Time]("Day")
				if disabled {
					day.Disabled()
				}
				return []field.IFormFieldResolvable[scheduleModel]{
					components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime(),
					day,
				}
			}
			timeOnly := []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime().HideCalendar(),
				components.NewTimeResolvable[scheduleModel, time.Time]("Day"),
			}
			for _, tc := range []struct {
				name   string
				schema []field.IFormFieldResolvable[scheduleModel]
				model  scheduleModel
				read   func(scheduleModel) time.Time
				path   string
				shown  string
				omit   string
				steps  []step
			}{
				{
					name: "date-only", schema: dateOnly(false), model: scheduleModel{Day: stored},
					read: func(m scheduleModel) time.Time { return m.Day }, path: "Day", shown: "2026-09-22T00:00:00.000",
					steps: []step{
						{"untouched", url.Values{"Opens": {"2026-01-02T09:00:00.000"}}, kept, "13:05:56 kept"},
						{"the same date picked", url.Values{"Day": {"2026-09-22T00:00:00.000"}}, kept, "13:05:56 kept"},
						{"another date picked", url.Values{"Day": {"2026-09-23T00:00:00.000"}}, func(saved time.Time) bool {
							return saved.Equal(time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC))
						}, "2026-09-23 at midnight UTC"},
					},
				},
				{
					name: "disabled date-only", schema: dateOnly(true), model: scheduleModel{Day: stored},
					read: func(m scheduleModel) time.Time { return m.Day }, path: "Day", shown: "2026-09-22T00:00:00.000", omit: "Day",
					steps: []step{{"untouched", url.Values{"Opens": {"2026-01-02T09:00:00.000"}}, kept, "13:05:56 kept"}},
				},
				{
					name: "time-only", schema: timeOnly, model: scheduleModel{Opens: stored},
					read: func(m scheduleModel) time.Time { return m.Opens }, path: "Opens", shown: shownClock,
					steps: []step{
						{"untouched", url.Values{"Day": {"2026-01-02T00:00:00.000"}}, kept, "2026-09-22 13:05:56 kept"},
						{"the same clock picked", url.Values{"Opens": {shownClock}}, kept, "2026-09-22 13:05:56 kept"},
						{"another clock picked", url.Values{"Opens": {"0001-01-01T10:30:00.000"}}, func(saved time.Time) bool {
							return saved.Year() == 0 && saved.Format("15:04:05") == "10:30:00"
						}, "10:30 on year 0"},
					},
				},
			} {
				for _, s := range tc.steps {
					for name, store := range scheduleStores(t, tc.model) {
						t.Run(tc.name+", "+s.name+", "+name, func(t *testing.T) {
							shown := editSchedule(t, store.driver, tc.schema, nil)
							if shown[tc.path] != tc.shown {
								t.Fatalf("the field shows %q, want %q", shown[tc.path], tc.shown)
							}
							// The browser sends every control but a disabled
							// one: those the user left alone as they were shown.
							post := url.Values{"Opens": {shown["Opens"]}, "Day": {shown["Day"]}}
							delete(post, tc.omit)
							touched := make([]string, 0, len(s.post))
							for name, value := range s.post {
								post[name] = value
								touched = append(touched, name)
							}
							editSchedule(t, store.driver, tc.schema, post, touched...)
							if saved := tc.read(store.read()); !s.check(saved) {
								t.Fatalf("stored %v after the save, want %s", saved, s.want)
							}
						})
					}
				}
			}
		})
	}
}
