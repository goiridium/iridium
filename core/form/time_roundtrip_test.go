package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	irdriver "github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type scheduleModel struct {
	ID    uint
	Opens time.Time
	Day   time.Time
}

func (m scheduleModel) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

// scheduleStore is a driver holding one stored row, and a way to read that
// row back as the driver stores it.
type scheduleStore struct {
	driver irdriver.IDriver[scheduleModel]
	read   func() scheduleModel
}

func scheduleStores(t *testing.T, stored scheduleModel) map[string]scheduleStore {
	t.Helper()
	stored.ID = 1
	rows := []scheduleModel{stored}
	slice := slicedriver.NewSliceDriver(&rows, nil)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&scheduleModel{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&stored).Error; err != nil {
		t.Fatal(err)
	}
	return map[string]scheduleStore{
		"slice driver": {driver: slice, read: func() scheduleModel { return rows[0] }},
		"GORM driver with SQLite": {driver: gormdriver.NewGormDriver[scheduleModel](db), read: func() scheduleModel {
			var row scheduleModel
			if err := db.First(&row, 1).Error; err != nil {
				t.Fatal(err)
			}
			return row
		}},
	}
}

// editSchedule loads the edit form for the stored row, returns what it shows,
// and saves values into it when given some. The values are the fields the
// user touched, unless touched names them.
func editSchedule(t *testing.T, d irdriver.IDriver[scheduleModel], schema []field.IFormFieldResolvable[scheduleModel], values url.Values, touched ...string) map[string]string {
	t.Helper()
	shown, status, body := saveSchedule(t, d, schema, values, touched...)
	if values != nil && status != http.StatusOK {
		t.Fatalf("save: status %d, body %q", status, body)
	}
	return shown
}

// saveSchedule is editSchedule answering the save's status and first body
// line instead of requiring a 200.
func saveSchedule(t *testing.T, d irdriver.IDriver[scheduleModel], schema []field.IFormFieldResolvable[scheduleModel], values url.Values, touched ...string) (map[string]string, int, string) {
	t.Helper()
	// configureStatefulForms starts from a new config: keep the app zone the
	// test pinned.
	zone := config.Config.TimeZone
	configureStatefulForms(t)
	config.Config.TimeZone = zone
	batch.RegisterUserType[scheduleModel]()
	viewdefaults.RegisterDefaultViews()
	definition := form.NewForm[scheduleModel](d).FEID("schedule").Operation("edit").Schema(schema...)
	resolvable := form.NewFormResolvable("schedule/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/schedule/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	shown := map[string]string{}
	for _, f := range checkpoint.FieldsArr {
		if value := f.GetValue(); len(value) > 0 {
			shown[f.GetFormName()] = value[0]
		}
	}
	if values != nil {
		if touched == nil {
			for name := range values {
				touched = append(touched, name)
			}
		}
		request := statefulFormRequest[scheduleModel](t, http.MethodPost, "/schedule/1/form/action?feid=schedule", checkpoint, cookies, "", values, touched, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/schedule/1/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return shown, response.Code, firstBodyLine(response.Body.String())
	}
	return shown, 0, ""
}

func pinAppZone(t *testing.T, name string) {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	original := config.Config.TimeZone
	config.Config.TimeZone = location
	t.Cleanup(func() { config.Config.TimeZone = original })
}

// A time-only value was stored on 0001-01-01, so midnight in UTC was the
// zero time: a UTC app saved 00:00 as no time and the field came back empty.
// Time-only values are now stored on 0000-01-01 and keep every clock, midnight
// included, through a save and a reload, in each driver and zone.
func TestTimeOnlyMidnightSurvivesSaveAndReload(t *testing.T) {
	for _, zone := range []string{"UTC", "America/Toronto"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			for _, clock := range []string{"00:00:00", "17:45:00"} {
				for name, store := range scheduleStores(t, scheduleModel{}) {
					t.Run(clock+" "+name, func(t *testing.T) {
						opens := []field.IFormFieldResolvable[scheduleModel]{
							components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime().HideCalendar(),
						}
						written := "0001-01-01T" + clock + ".000"
						editSchedule(t, store.driver, opens, url.Values{"Opens": {written}})
						saved := store.read().Opens
						if saved.IsZero() || saved.Year() != 0 || saved.Format("15:04:05") != clock {
							t.Fatalf("saved %v, want %s on year 0", saved, clock)
						}
						if shown := editSchedule(t, store.driver, opens, nil)["Opens"]; shown != written {
							t.Fatalf("the reloaded field shows %q, want %q", shown, written)
						}
					})
				}
			}
		})
	}
}

// A date-only field converted the stored time to the app's or field's zone:
// a DATE column read as midnight UTC showed the day before west of UTC. A
// date-only field now shows and saves a calendar date, stored at midnight
// UTC, whatever the zones.
func TestDateOnlyFieldsKeepTheirCalendarDate(t *testing.T) {
	march1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	for _, zone := range []string{"UTC", "America/Toronto", "Asia/Tokyo"} {
		t.Run(zone, func(t *testing.T) {
			pinAppZone(t, zone)
			for name, store := range scheduleStores(t, scheduleModel{Day: march1}) {
				t.Run(name, func(t *testing.T) {
					for _, fieldZone := range []string{"", "America/Toronto", "Asia/Tokyo"} {
						day := components.NewTimeResolvable[scheduleModel, time.Time]("Day")
						if fieldZone != "" {
							day.Timezone(fieldZone)
						}
						schema := []field.IFormFieldResolvable[scheduleModel]{day}
						if shown := editSchedule(t, store.driver, schema, nil)["Day"]; shown != "2026-03-01T00:00:00.000" {
							t.Fatalf("field zone %q: a stored 2026-03-01 shows as %q", fieldZone, shown)
						}
						editSchedule(t, store.driver, schema, url.Values{"Day": {"2026-03-01T00:00:00.000"}})
						if saved := store.read().Day; !saved.Equal(march1) {
							t.Fatalf("field zone %q: saving 2026-03-01 stored %v, want midnight UTC", fieldZone, saved)
						}
					}
				})
			}
		})
	}
}

// MinDate on a date-only field compares calendar dates, but an explicit date
// rule compared the field's value (the picked date at midnight UTC) with its
// bound as an instant: DateAfterOrEqual with local midnight on 1 January in
// Toronto (05:00 UTC) refused 1 January itself. Date rules compare the bound
// as the field holds its values, so the same day passes and the day before
// is still refused.
func TestDateRulesOnADateOnlyFieldCompareCalendarDates(t *testing.T) {
	pinAppZone(t, "America/Toronto")
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	newYear := time.Date(2026, 1, 1, 0, 0, 0, 0, toronto)
	for value, want := range map[string]int{
		"2026-01-01T00:00:00.000": http.StatusOK,
		"2025-12-31T00:00:00.000": http.StatusUnprocessableEntity,
	} {
		store := scheduleStores(t, scheduleModel{Day: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)})["slice driver"]
		schema := []field.IFormFieldResolvable[scheduleModel]{
			components.NewTimeResolvable[scheduleModel, time.Time]("Day").DateAfterOrEqual(newYear),
		}
		if _, status, body := saveSchedule(t, store.driver, schema, url.Values{"Day": {value}}); status != want {
			t.Errorf("Day %s: status %d, want %d (%q)", value, status, want, body)
		}
	}
}

// A time-only value was stored on 0000-01-01 in the app's zone, where year 0
// is in the zone's local mean time: 14:45 in Toronto was saved as 14:45
// -0517 LMT, and converting it to UTC, as drivers and JSON encoders do, gave
// 20:02:32. It is stored in UTC, so its clock survives the conversion, and it
// reloads as the same clock, in each driver.
func TestTimeOnlyValuesAreStoredInUTC(t *testing.T) {
	pinAppZone(t, "America/Toronto")
	for name, store := range scheduleStores(t, scheduleModel{}) {
		t.Run(name, func(t *testing.T) {
			opens := []field.IFormFieldResolvable[scheduleModel]{
				components.NewTimeResolvable[scheduleModel, time.Time]("Opens").ShowTime().HideCalendar(),
			}
			editSchedule(t, store.driver, opens, url.Values{"Opens": {"0001-01-01T14:45:00.000"}})
			saved := store.read().Opens
			if got := saved.UTC().Format("15:04:05"); got != "14:45:00" {
				t.Fatalf("saved %v, which is %s in UTC, want 14:45:00", saved, got)
			}
			if shown := editSchedule(t, store.driver, opens, nil)["Opens"]; shown != "0001-01-01T14:45:00.000" {
				t.Fatalf("the reloaded field shows %q, want 0001-01-01T14:45:00.000", shown)
			}
		})
	}
}
