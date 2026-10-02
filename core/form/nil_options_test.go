package form_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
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

// An options map given as nil (a lookup that found nothing, passed on as it
// is) panicked on every render of the field. It now counts as no options.
func TestNilOptionsRenderAsNoOptions(t *testing.T) {
	var none collections.IOrderedMap[string, string]
	for name, schema := range map[string]field.IFormFieldResolvable[nativeCountryModel]{
		"select, OptionsOrderedMap(nil)":        components.NewSelectResolvable[nativeCountryModel, string]("Country").OptionsOrderedMap(none),
		"native select, OptionsOrderedMap(nil)": components.NewSelectResolvable[nativeCountryModel, string]("Country").OptionsOrderedMap(none).Native(),
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[nativeCountryModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []nativeCountryModel{{ID: 1, Country: "ca"}}
			definition := form.NewForm[nativeCountryModel](slicedriver.NewSliceDriver(&rows, nil)).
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
		typedNil := (*collections.OrderedMap[string, string])(nil)
		for _, c := range []templ.Component{
			components.NewSelectConcrete("Country").Options(none).Component(),
			components.NewSelectNativeConcrete("Country").Options(typedNil).Component(),
			components.NewRadioConcrete("Country").Options(none).Component(),
			blocks.NewTabButtonsConcrete().Options(typedNil).Component(),
		} {
			renderWithoutPanic(t, c)
		}
	})
}
