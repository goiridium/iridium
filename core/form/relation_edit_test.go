package form_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	irdriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/network/wrapper"
)

// personEditForm edits a person's name, their company's name and their cars.
func personEditForm(t *testing.T, d irdriver.IDriver[displayPerson]) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[displayPerson]()
	viewdefaults.RegisterDefaultViews()
	definition := form.New[displayPerson](d).
		ID("person").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			layout.NewCard[displayPerson]("Person").Schema(
				fields.NewInput[displayPerson]("Name").Required(),
				fields.NewInput[displayPerson]("Company.Name").Label("Company"),
				repeater.NewRepeater[displayPerson]("Cars").Schema(
					fields.NewInput[displayPerson]("Make"),
					fields.NewInput[displayPerson]("Year"),
				),
			),
		).
		Action(func(ctx *ctxform.FormSubmit[displayPerson]) error {
			_, err := ctx.Save()
			return err
		})
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("people/{id}", definition), wrapper.NewGeneralMux(mux))
	return mux
}

// An edit form's save reached the GORM driver's Update, which saved only the
// person's own columns: an edited company name, an edited car and an added
// car were dropped, and the form re-rendered without them. The GORM driver
// now stores what the slice driver does. #81.
func TestEditFormSavesItsRelatedRecords(t *testing.T) {
	for driverName := range peopleStores(t) {
		t.Run(driverName, func(t *testing.T) {
			store := peopleStores(t)[driverName]
			mux := personEditForm(t, store.driver)
			const action, page = "/people/1/form/action?feid=person", "/people/1/edit"
			body, cookies := fillForm(t, mux, "/people/1/form")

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
			if added.Code != http.StatusOK {
				t.Fatalf("adding a car: status %d, body %q", added.Code, firstBodyLine(added.Body.String()))
			}
			body, cookies = added.Body.String(), keepCookies(cookies, added)

			saved := browserSubmit(t, mux, action, page, body, cookies, url.Values{
				"Name":         {"Ada L."},
				"Company.Name": {"Acme Corp"},
				"Cars[0].Make": {"Volvo XC"},
				"Cars[2].Make": {"Polestar"},
				"Cars[2].Year": {"2024"},
			})
			if saved.Code != http.StatusOK {
				t.Fatalf("save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
			}

			stored := store.stored()
			for _, want := range []string{`"Name":"Ada L."`, `"Name":"Acme Corp"`, `"Make":"Volvo XC","Year":2019`, `"Make":"Saab","Year":1998`, `"Make":"Polestar","Year":2024`} {
				if !strings.Contains(stored, want) {
					t.Errorf("the store lacks %s:\n%s", want, stored)
				}
			}
			if strings.Contains(stored, `"Name":"Acme"`) || strings.Contains(stored, `"Make":"Volvo"`) {
				t.Errorf("the store kept an old value:\n%s", stored)
			}
			rerendered := saved.Body.String()
			for _, want := range []string{"Acme Corp", "Volvo XC", "Polestar"} {
				if !strings.Contains(rerendered, want) {
					t.Errorf("the form the save re-rendered lacks %q", want)
				}
			}
		})
	}
}
