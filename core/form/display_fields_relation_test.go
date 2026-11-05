package form_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	irdriver "github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/display"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type displayCompany struct {
	ID      uint
	Name    string
	Country string
}

type displayCar struct {
	ID       uint
	PersonID uint
	Make     string
	Year     int
}

// displayPerson belongs to a company, which a person may not have, and has
// many cars.
type displayPerson struct {
	ID        uint
	Name      string
	CompanyID *uint
	Company   *displayCompany
	Cars      []displayCar `gorm:"foreignKey:PersonID"`
}

func (p displayPerson) GetID() string {
	if p.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(p.ID), 10)
}

func displayPeople() []displayPerson {
	acme := uint(1)
	return []displayPerson{
		{ID: 1, Name: "Ada", CompanyID: &acme, Company: &displayCompany{ID: 1, Name: "Acme", Country: "CA"},
			Cars: []displayCar{{ID: 1, PersonID: 1, Make: "Volvo", Year: 2019}, {ID: 2, PersonID: 1, Make: "Saab", Year: 1998}}},
		{ID: 2, Name: "Grace", Cars: []displayCar{}},
	}
}

// peopleStore is a driver holding displayPeople, and a way to read back
// everything it stores: each person with their company and cars, and every
// company and car row.
type peopleStore struct {
	driver irdriver.IDriver[displayPerson]
	stored func() string
}

func peopleStores(t *testing.T) map[string]peopleStore {
	t.Helper()
	rows := displayPeople()
	slice := slicedriver.NewSliceDriver(&rows, nil)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&displayCompany{}, &displayPerson{}, &displayCar{}); err != nil {
		t.Fatal(err)
	}
	people := displayPeople()
	if err := db.Create(&people).Error; err != nil {
		t.Fatal(err)
	}
	return map[string]peopleStore{
		"slice driver": {driver: slice, stored: func() string { return storedJSON(t, rows, nil, nil) }},
		"GORM driver with SQLite": {driver: gormdriver.NewGormDriver[displayPerson](db), stored: func() string {
			var (
				people    []displayPerson
				companies []displayCompany
				cars      []displayCar
			)
			if err := db.Preload("Company").Preload("Cars", func(q *gorm.DB) *gorm.DB { return q.Order("id") }).Order("id").Find(&people).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Order("id").Find(&companies).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Order("id").Find(&cars).Error; err != nil {
				t.Fatal(err)
			}
			return storedJSON(t, people, companies, cars)
		}},
	}
}

func storedJSON(t *testing.T, values ...any) string {
	t.Helper()
	out, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// personForm is an edit form showing a person's company and cars with display
// fields, beside an input for their name.
func personForm(t *testing.T, d irdriver.IDriver[displayPerson]) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[displayPerson]()
	viewdefaults.RegisterDefaultViews()
	definition := form.NewForm[displayPerson](d).
		FEID("person").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			layout.NewCardResolvable[displayPerson]("Person").Schema(
				components.NewInputResolvable[displayPerson, string]("Name").Required(),
				display.NewTextResolvable[displayPerson]("Company.Name").Label("Company").Placeholder("No company"),
				display.NewBadgeResolvable[displayPerson]("Company.Country").Label("Country").Placeholder("No country"),
				display.NewRepeaterResolvable[displayPerson]("Cars").Placeholder("No cars").Schema(
					display.NewTextResolvable[displayPerson]("Make"),
					display.NewTextResolvable[displayPerson]("Year"),
				),
			),
		).
		Action(func(ctx *ctxForm.FormSubmit[displayPerson]) error {
			_, err := ctx.Save()
			return err
		})
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("people/{id}", definition), wrapper.NewGeneralMux(mux))
	return mux
}

// carsShown returns the cars the form in body shows, as "Make Year".
func carsShown(t *testing.T, body string) []string {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return doc.Find("li.ir-display-repeater-item").Map(func(_ int, item *goquery.Selection) string {
		return cellTexts(item.Find(".ir-display-value"))
	})
}

// A display field on a related record loads the relation as an input on it
// does ("Company.Name" loads Company, a display repeater of has-many rows
// loads them), shows a placeholder when there is no related record, and a
// save of the form, honest or forged, leaves every related row as it was.
func TestDisplayFieldsOnRelatedRecords(t *testing.T) {
	for driverName := range peopleStores(t) {
		t.Run(driverName, func(t *testing.T) {
			t.Run("show the related records", func(t *testing.T) {
				store := peopleStores(t)[driverName]
				mux := personForm(t, store.driver)

				body, _ := fillForm(t, mux, "/people/1/form")
				shown := displayedValues(t, body)
				if shown["Company"] != "Acme" || shown["Country"] != "CA" {
					t.Errorf("Ada's form shows company %q in %q, want Acme in CA", shown["Company"], shown["Country"])
				}
				if cars := strings.Join(carsShown(t, body), ", "); cars != "Volvo|2019, Saab|1998" {
					t.Errorf("Ada's form shows cars %q", cars)
				}

				body, _ = fillForm(t, mux, "/people/2/form")
				shown = displayedValues(t, body)
				if shown["Company"] != "No company" || shown["Country"] != "No country" {
					t.Errorf("Grace, with no company, shows company %q in %q", shown["Company"], shown["Country"])
				}
				if cars := carsShown(t, body); len(cars) != 0 || !strings.Contains(body, "No cars") {
					t.Errorf("Grace, with no cars, shows %q", cars)
				}
			})

			for _, person := range []struct {
				id   string
				name string
			}{{"1", "Ada"}, {"2", "Grace"}} {
				t.Run("save a person with "+map[string]string{"1": "a company and cars", "2": "neither"}[person.id], func(t *testing.T) {
					store := peopleStores(t)[driverName]
					mux := personForm(t, store.driver)
					before := store.stored()
					path := "/people/" + person.id
					body, cookies := fillForm(t, mux, path+"/form")

					saved := browserSubmit(t, mux, path+"/form/action?feid=person", path+"/edit", body, cookies, url.Values{"Name": {person.name + " L."}})
					if saved.Code != http.StatusOK {
						t.Fatalf("save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
					}
					want := strings.Replace(before, `"Name":"`+person.name+`"`, `"Name":"`+person.name+` L."`, 1)
					if got := store.stored(); got != want {
						t.Fatalf("the save stored\n%s\nwant only the name changed:\n%s", got, want)
					}
					cookies = keepCookies(cookies, saved)
					shown := displayedValues(t, saved.Body.String())
					if person.id == "1" && (shown["Company"] != "Acme" || len(carsShown(t, saved.Body.String())) != 2) {
						t.Errorf("the form the save re-rendered shows company %q and cars %q", shown["Company"], carsShown(t, saved.Body.String()))
					}

					again := browserSubmit(t, mux, path+"/form/action?feid=person", path+"/edit", saved.Body.String(), cookies, url.Values{"Name": {person.name}})
					if again.Code != http.StatusOK {
						t.Fatalf("second save: status %d, body %q", again.Code, firstBodyLine(again.Body.String()))
					}
					if got := store.stored(); got != before {
						t.Fatalf("after saving the name back, the store holds\n%s\nwant\n%s", got, before)
					}
				})
			}

			// Each forged submission also changes the name, as an honest one
			// would, so a save that went through shows in the store.
			t.Run("refuse a forged change to the related records", func(t *testing.T) {
				for _, c := range []struct {
					name   string
					forged url.Values
					// add sends a command adding a car first, as the browser
					// does before it sends the new car's values.
					add bool
				}{
					{name: "company values", forged: url.Values{"Company.Name": {"Forged"}, "Company.Country": {"XX"}}},
					{name: "the company's key", forged: url.Values{"CompanyID": {"9"}, "Company.ID": {"9"}}},
					{name: "car values", forged: url.Values{"Cars[0].Make": {"Forged"}, "Cars[0].Year": {"1"}, "Cars[1].Make": {"Forged"}}},
					{name: "a car added", forged: url.Values{"Cars[2].Make": {"Added"}, "Cars[2].Year": {"2024"}}, add: true},
				} {
					t.Run(c.name, func(t *testing.T) {
						store := peopleStores(t)[driverName]
						mux := personForm(t, store.driver)
						before := store.stored()
						const action, page = "/people/1/form/action?feid=person", "/people/1/edit"
						body, cookies := fillForm(t, mux, "/people/1/form")
						if c.add {
							meta, err := json.Marshal(formstate.SubmissionMeta{
								Version:  formstate.SubmissionMetaProtocolVersion,
								Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "Cars"}},
							})
							if err != nil {
								t.Fatal(err)
							}
							values := browserValues(t, body)
							values.Set(form.MetaFieldName, string(meta))
							added := postForm(mux, action, page, values, cookies, "")
							if added.Code == http.StatusInternalServerError {
								t.Fatalf("adding a car failed the server: %q", firstBodyLine(added.Body.String()))
							}
							if added.Code == http.StatusOK {
								body, cookies = added.Body.String(), keepCookies(cookies, added)
							}
						}
						changes := url.Values{"Name": {"Ada L."}}
						for key, items := range c.forged {
							changes[key] = items
						}
						// Refused (400, 422) or saved without the forged values
						// (200), never a server failure.
						response := browserSubmit(t, mux, action, page, body, cookies, changes)
						switch response.Code {
						case http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity:
						default:
							t.Fatalf("the forged submission: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
						}
						want := strings.Replace(before, `"Name":"Ada"`, `"Name":"Ada L."`, 1)
						if got := store.stored(); got != want && got != before {
							t.Fatalf("the forged submission (status %d) changed a related record:\n%s\nwant\n%s", response.Code, got, want)
						}
						if got := store.stored(); response.Code == http.StatusOK && got != want {
							t.Fatalf("the forged submission answered 200 but did not save the name:\n%s", got)
						}
					})
				}
			})
		})
	}
}
