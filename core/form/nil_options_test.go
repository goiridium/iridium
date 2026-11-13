package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// renderWithoutPanic renders c and reports a panic as a test failure.
func renderWithoutPanic(t *testing.T, c templ.Component) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("rendering panicked: %v", recovered)
		}
	}()
	var markup bytes.Buffer
	if err := c.Render(context.Background(), &markup); err != nil {
		t.Fatal(err)
	}
}

// Options given as nil (a lookup that found nothing, passed on as it is)
// panicked on every render of the field. They count as no options.
func TestNilOptionsRenderAsNoOptions(t *testing.T) {
	for name, schema := range map[string]field.IFormFieldResolvable[nativeCountryModel]{
		"select, Options(nil)":        components.NewSelectResolvable[nativeCountryModel]("Country").Options(nil),
		"native select, Options(nil)": components.NewSelectResolvable[nativeCountryModel]("Country").Options(nil).Native(),
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[nativeCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []nativeCountryModel{{ID: 1, Country: "ca"}}
			definition := form.New[nativeCountryModel](slicedriver.New(&rows, nil)).
				FEID("country").
				Operation("edit").
				Schema(schema)
			resolvable := form.NewFormResolvable("country/{id}", definition)
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(http.NewServeMux()))
			initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
			initial.SetPathValue("id", "1")
			var checkpoint *form.FormConcrete
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("resolving the form panicked: %v", recovered)
					}
				}()
				checkpoint, _ = renderStatefulFormRequest(t, resolvable, initial)
			}()
			for _, f := range checkpoint.FieldsArr {
				renderWithoutPanic(t, f.Component())
			}
		})
	}

	t.Run("concretes given Options(nil)", func(t *testing.T) {
		viewdefaults.RegisterDefaultViews()
		for _, c := range []templ.Component{
			components.NewSelectConcrete("Country").Options(nil).Component(),
			components.NewSelectNativeConcrete("Country").Options(nil).Component(),
			components.NewRadioConcrete("Country").Options(nil).Component(),
			blocks.NewTabButtonsConcrete().Options(nil).Component(),
		} {
			renderWithoutPanic(t, c)
		}
	})
}
