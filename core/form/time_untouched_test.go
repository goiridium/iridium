package form_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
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
				day := fields.NewTime[scheduleModel]("Day")
				if disabled {
					day.Disabled()
				}
				return []field.IFormFieldResolvable[scheduleModel]{
					fields.NewTime[scheduleModel]("Opens").ShowTime(),
					day,
				}
			}
			timeOnly := []field.IFormFieldResolvable[scheduleModel]{
				fields.NewTime[scheduleModel]("Opens").ShowTime().HideCalendar(),
				fields.NewTime[scheduleModel]("Day"),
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

// A form read a stored time as its wall clock in the app's zone, to the
// millisecond. That doesn't say which instant it was in the hour that repeats
// when the clocks go back, so a save that left the field alone moved 06:30 UTC
// on 2026-11-01 to 05:30 in a Toronto app; and it dropped the rest of a time
// stored to the microsecond.
func TestUntouchedTimesKeepTheirInstant(t *testing.T) {
	for _, zone := range []string{"UTC", "America/Toronto"} {
		for name, stored := range map[string]time.Time{
			"first pass of a repeated hour":  time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC),
			"second pass of a repeated hour": time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC),
			"microseconds":                   time.Date(2026, 9, 22, 13, 5, 56, 123456000, time.UTC),
			"an ordinary time":               time.Date(2026, 9, 22, 13, 5, 56, 0, time.UTC),
		} {
			for kind, schema := range map[string]*fields.TimeResolvable[scheduleModel]{
				"date and time": fields.NewTime[scheduleModel]("Opens").ShowTime(),
				"another zone":  fields.NewTime[scheduleModel]("Opens").ShowTime().Timezone("Europe/Paris"),
				"date-only":     fields.NewTime[scheduleModel]("Opens"),
				"time-only":     fields.NewTime[scheduleModel]("Opens").ShowTime().HideCalendar(),
			} {
				for driver, store := range scheduleStores(t, scheduleModel{Opens: stored}) {
					t.Run(zone+", "+name+", "+kind+", "+driver, func(t *testing.T) {
						pinAppZone(t, zone)
						untouched := timeSchema(schema)
						shown := editSchedule(t, store.driver, untouched, nil)
						// The browser sends the field as it was shown.
						post := url.Values{"Opens": {shown["Opens"]}, "Day": {"2026-01-02T00:00:00.000"}}
						editSchedule(t, store.driver, untouched, post, "Day")
						if saved := store.read().Opens; !saved.Equal(stored) {
							t.Fatalf("stored %v after the save, want %v", saved.UTC(), stored)
						}
					})
				}
			}
		}
	}
}

func timeSchema(opens *fields.TimeResolvable[scheduleModel]) []field.IFormFieldResolvable[scheduleModel] {
	return []field.IFormFieldResolvable[scheduleModel]{opens, fields.NewTime[scheduleModel]("Day")}
}

// Postgres hands a stored time back in the server's zone, where 0000-01-01 is
// in local mean time (Toronto's is -5:17:32): a time of day stored as 08:00
// UTC came back as 02:42:28. A time-only field showed that clock, and a save
// that left the field alone stored it as 02:42:28 UTC; a time that came back
// on the year before couldn't be read at all. The field reads the clock in
// UTC, as it writes it.
func TestTimeOfDayHandedBackInAnotherZoneKeepsItsClock(t *testing.T) {
	toronto, _ := time.LoadLocation("America/Toronto")
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	schema := []field.IFormFieldResolvable[scheduleModel]{
		fields.NewTime[scheduleModel]("Opens").ShowTime().HideCalendar(),
		fields.NewTime[scheduleModel]("Day"),
	}
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			for name, tc := range map[string]struct {
				handed time.Time
				clock  string
			}{
				"08:00 in Toronto":                  {time.Date(0, time.January, 1, 8, 0, 0, 0, time.UTC).In(toronto), "08:00:00"},
				"03:00 in Toronto, the year before": {time.Date(0, time.January, 1, 3, 0, 0, 0, time.UTC).In(toronto), "03:00:00"},
				"23:00 in Tokyo, the year after":    {time.Date(0, time.January, 1, 23, 0, 0, 0, time.UTC).In(tokyo), "23:00:00"},
			} {
				t.Run(name, func(t *testing.T) {
					rows := []scheduleModel{{ID: 1, Opens: tc.handed}}
					d := slicedriver.New(&rows, nil)
					shown := editSchedule(t, d, schema, nil)
					if want := "0001-01-01T" + tc.clock + ".000"; shown["Opens"] != want {
						t.Fatalf("the field shows %q, want %q", shown["Opens"], want)
					}
					editSchedule(t, d, schema, url.Values{"Opens": {shown["Opens"]}, "Day": {"2026-01-02T00:00:00.000"}}, "Day")
					if saved := rows[0].Opens.UTC(); saved.Year() != 0 || saved.Format("15:04:05") != tc.clock {
						t.Fatalf("stored %v after a save that left the field alone, want %s UTC on 0000-01-01", rows[0].Opens, tc.clock)
					}
				})
			}
		})
	}
}
