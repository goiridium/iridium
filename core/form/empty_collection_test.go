package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type garageCar struct {
	ID   uint
	Make string
}

type garage struct {
	ID   uint
	Name string
	Cars []garageCar
}

// A save rebuilt a repeater's list from the form's values, where a list with
// no rows has no values: a stored empty list came back nil, which a JSON
// column stores as null instead of []. A list with no rows keeps the record's
// empty list; a nil one stays nil.
func TestASaveKeepsAnEmptyListEmpty(t *testing.T) {
	for name, disabled := range map[string]bool{"editable repeater": false, "disabled repeater": true} {
		for _, stored := range []struct {
			name string
			cars []garageCar
		}{{"empty", []garageCar{}}, {"nil", nil}} {
			t.Run(name+", "+stored.name+" list", func(t *testing.T) {
				configureStatefulForms(t)
				batch.RegisterUserType[garage]()
				viewdefaults.RegisterDefaultViews()
				rows := []garage{{ID: 1, Name: "North", Cars: stored.cars}}
				cars := repeater.NewRepeaterResolvable[garage]("Cars").Schema(
					components.NewInputResolvable[garage, string]("Make"),
				)
				if disabled {
					cars.Disabled()
				}
				definition := form.NewForm[garage](slicedriver.NewSliceDriver(&rows, nil)).
					FEID("garage").Operation("edit").
					Schema(components.NewInputResolvable[garage, string]("Name"), cars).
					Action(func(ctx *ctxForm.FormSubmit[garage]) error { _, err := ctx.Save(); return err })
				mux := http.NewServeMux()
				form.RegisterRoutes(form.NewFormResolvable("garages/{id}", definition), wrapper.NewGeneralMux(mux))

				body, cookies := fillForm(t, mux, "/garages/1/form")
				saved := browserSubmit(t, mux, "/garages/1/form/action?feid=garage", "/garages/1/edit", body, cookies, url.Values{"Name": {"North lot"}})
				if saved.Code != http.StatusOK || rows[0].Name != "North lot" {
					t.Fatalf("save: status %d, name %q, body %q", saved.Code, rows[0].Name, firstBodyLine(saved.Body.String()))
				}
				if got, want := rows[0].Cars == nil, stored.cars == nil; got != want || len(rows[0].Cars) != 0 {
					t.Errorf("the save stored Cars %#v (nil %t), want %#v (nil %t)", rows[0].Cars, got, stored.cars, want)
				}
			})
		}
	}
}
