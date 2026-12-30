package form_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	irdriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type nullablePerson struct {
	ID          uint
	Nickname    sql.NullString
	Age         sql.NullInt64
	ActivatedAt sql.NullTime
}

func (m nullablePerson) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func nullablePersonStores(t *testing.T, stored nullablePerson) map[string]struct {
	driver irdriver.IDriver[nullablePerson]
	read   func() nullablePerson
} {
	t.Helper()
	stored.ID = 1
	rows := []nullablePerson{stored}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&nullablePerson{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&stored).Error; err != nil {
		t.Fatal(err)
	}
	return map[string]struct {
		driver irdriver.IDriver[nullablePerson]
		read   func() nullablePerson
	}{
		"slice driver": {slicedriver.New(&rows, nil), func() nullablePerson { return rows[0] }},
		"GORM driver with SQLite": {gormdriver.New[nullablePerson](db), func() nullablePerson {
			var row nullablePerson
			if err := db.First(&row, 1).Error; err != nil {
				t.Fatal(err)
			}
			return row
		}},
	}
}

func nullablePersonSchema(activatedAt *fields.TimeResolvable[nullablePerson]) []field.IFormFieldResolvable[nullablePerson] {
	return []field.IFormFieldResolvable[nullablePerson]{
		fields.NewInput[nullablePerson]("Nickname"),
		fields.NewInput[nullablePerson]("Age").Integer(),
		activatedAt,
	}
}

// editNullablePerson loads the edit form for the stored person, returns what
// its fields show, and saves values into it when given some. The values are
// the fields the user touched, unless touched names them.
func editNullablePerson(t *testing.T, d irdriver.IDriver[nullablePerson], schema []field.IFormFieldResolvable[nullablePerson], values url.Values, touched ...string) map[string]string {
	t.Helper()
	zone := apptest.Config().TimeZone
	configureStatefulForms(t)
	apptest.Config().TimeZone = zone
	batch.RegisterUserType[nullablePerson]()
	viewdefaults.RegisterDefaultViews()
	definition := form.New[nullablePerson](d).ID("person").Operation("edit").Schema(schema...)
	resolvable := form.NewFormResolvable("person/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/person/1/form", nil)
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
		request := statefulFormRequest[nullablePerson](t, http.MethodPost, "/person/1/form/action?feid=person", checkpoint, cookies, "", values, touched, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/person/1/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
		}
	}
	return shown
}

// A field on one of database/sql's null types (sql.NullString, sql.NullTime,
// ...) showed nothing, and a value saved through it was dropped: the model's
// values held it only under its parts (Nickname.String, Nickname.Valid). Its
// field now shows and saves its value, and an empty value saves NULL.
func TestFieldsOnNullTypes(t *testing.T) {
	pinAppZone(t, "America/Toronto")
	activated := time.Date(2026, 12, 1, 15, 30, 0, 0, time.UTC)
	schema := nullablePersonSchema(fields.NewTime[nullablePerson]("ActivatedAt").ShowTime())
	for name, store := range nullablePersonStores(t, nullablePerson{
		Nickname:    sql.NullString{String: "Amazing", Valid: true},
		Age:         sql.NullInt64{Int64: 85, Valid: true},
		ActivatedAt: sql.NullTime{Time: activated, Valid: true},
	}) {
		t.Run(name, func(t *testing.T) {
			shown := editNullablePerson(t, store.driver, schema, nil)
			if shown["Nickname"] != "Amazing" || shown["Age"] != "85" || shown["ActivatedAt"] != "2026-12-01T10:30:00.000" {
				t.Fatalf("the form shows %v, want the stored nickname, age and time", shown)
			}

			editNullablePerson(t, store.driver, schema, url.Values{"Nickname": {"Grandma COBOL"}, "Age": {"86"}, "ActivatedAt": {"2026-12-02T09:00:00.000"}})
			saved := store.read()
			if saved.Nickname != (sql.NullString{String: "Grandma COBOL", Valid: true}) || saved.Age != (sql.NullInt64{Int64: 86, Valid: true}) ||
				!saved.ActivatedAt.Valid || !saved.ActivatedAt.Time.Equal(time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC)) {
				t.Fatalf("saved %+v, want the values typed", saved)
			}

			editNullablePerson(t, store.driver, schema, url.Values{"Nickname": {""}, "Age": {""}, "ActivatedAt": {""}})
			if saved := store.read(); saved.Nickname.Valid || saved.Age.Valid || saved.ActivatedAt.Valid {
				t.Fatalf("saved %+v, want emptied fields stored as NULL", saved)
			}
			if shown := editNullablePerson(t, store.driver, schema, nil); shown["Nickname"] != "" || shown["Age"] != "" || shown["ActivatedAt"] != "" {
				t.Fatalf("the form shows %v for NULLs, want nothing", shown)
			}
		})
	}
}

// A stored sql.NullTime nobody touched is saved unchanged, as a time.Time is,
// though the field shows it to the millisecond; so is a disabled one, which
// the browser doesn't send.
func TestUntouchedNullTimeKeepsItsInstant(t *testing.T) {
	pinAppZone(t, "America/Toronto")
	activated := time.Date(2026, 12, 1, 15, 30, 0, 123456000, time.UTC)
	for kind, activatedAt := range map[string]*fields.TimeResolvable[nullablePerson]{
		"untouched": fields.NewTime[nullablePerson]("ActivatedAt").ShowTime(),
		"disabled":  fields.NewTime[nullablePerson]("ActivatedAt").ShowTime().Disabled(),
	} {
		schema := nullablePersonSchema(activatedAt)
		for name, store := range nullablePersonStores(t, nullablePerson{ActivatedAt: sql.NullTime{Time: activated, Valid: true}}) {
			t.Run(kind+", "+name, func(t *testing.T) {
				shown := editNullablePerson(t, store.driver, schema, nil)
				// The browser sends the fields the user left alone as they
				// were shown, and no disabled one.
				post := url.Values{"Nickname": {"Ada"}, "Age": {shown["Age"]}}
				if kind == "untouched" {
					post.Set("ActivatedAt", shown["ActivatedAt"])
				}
				editNullablePerson(t, store.driver, schema, post, "Nickname")
				if saved := store.read(); !saved.ActivatedAt.Valid || !saved.ActivatedAt.Time.Equal(activated) {
					t.Fatalf("saved %v, want %v unchanged", saved.ActivatedAt, activated)
				}
			})
		}
	}
}

// The model codec writes a null type as one value, keeps its parts for a
// field that names one of them, and reads a value back into it, empty as NULL.
func TestNullTypesAreOneFormValue(t *testing.T) {
	type model struct {
		Name    sql.NullString
		Active  sql.NullBool
		Score   sql.Null[float64]
		Missing sql.NullString
	}
	ctx := context.Background()
	values, err := form.ParseTypeToValues(ctx, &model{
		Name:   sql.NullString{String: "Ada", Valid: true},
		Active: sql.NullBool{Bool: false, Valid: true},
		Score:  sql.Null[float64]{V: 2.5, Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"Name": "Ada", "Name.String": "Ada", "Active": "false", "Score": "2.5", "Missing": "", "Missing.Valid": "false"} {
		if got, ok := values[key]; !ok || len(got) != 1 || got[0] != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	decoded, err := form.FormValuesToType[model](ctx, url.Values{"Name": {"Grace"}, "Active": {"true"}, "Score": {""}, "Missing": {"found"}})
	if err != nil {
		t.Fatal(err)
	}
	want := model{
		Name:    sql.NullString{String: "Grace", Valid: true},
		Active:  sql.NullBool{Bool: true, Valid: true},
		Missing: sql.NullString{String: "found", Valid: true},
	}
	if *decoded != want {
		t.Fatalf("decoded %+v, want %+v", *decoded, want)
	}
}
