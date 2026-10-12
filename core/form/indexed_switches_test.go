package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type servicesModel struct {
	ID              uint
	EnabledServices []bool
}

func (m servicesModel) GetID() uint { return m.ID }

// A switch submitted as the "false" it was shown is not written to the draft,
// and the slice was sized by the last position that had a value: three
// switches on a []bool with only the first on saved [true], and with only
// the second on [false true]. Each switch the form shows owns its position.
func TestSwitchesOnSlicePositionsSaveEveryPosition(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[servicesModel]()
	viewdefaults.RegisterDefaultViews()

	for name, tc := range map[string]struct {
		submitted url.Values
		want      []bool
	}{
		"first on":   {url.Values{"EnabledServices[0]": {"true"}}, []bool{true, false, false}},
		"second on":  {url.Values{"EnabledServices[1]": {"true"}}, []bool{false, true, false}},
		"last on":    {url.Values{"EnabledServices[2]": {"true"}}, []bool{false, false, true}},
		"all off":    {url.Values{"EnabledServices[0]": {"false"}}, []bool{false, false, false}},
		"others off": {url.Values{"EnabledServices[0]": {"true"}, "EnabledServices[1]": {"false"}, "EnabledServices[2]": {"false"}}, []bool{true, false, false}},
	} {
		t.Run(name, func(t *testing.T) {
			var saved []bool
			definition := form.NewForm[servicesModel](nil).
				FEID("services").
				Operation("create").
				Schema(
					components.NewSwitchResolvable[servicesModel, bool]("EnabledServices[0]"),
					components.NewSwitchResolvable[servicesModel, bool]("EnabledServices[1]"),
					components.NewSwitchResolvable[servicesModel, bool]("EnabledServices[2]").Checkbox(),
				).
				Action(func(ctx *ctxForm.FormSubmit[servicesModel]) error {
					model, err := ctx.FormModel()
					if err != nil {
						return err
					}
					saved = model.EnabledServices
					return nil
				})
			resolvable := form.NewFormResolvable("services", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/services/form", nil))
			touched := make([]string, 0, len(tc.submitted))
			for path := range tc.submitted {
				touched = append(touched, path)
			}
			request := statefulFormRequest[servicesModel](t, http.MethodPost, "/services/form/action?feid=services", checkpoint, cookies, "", tc.submitted, touched, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/services/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("submit: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if !reflect.DeepEqual(saved, tc.want) {
				t.Fatalf("saved %v, want %v", saved, tc.want)
			}
		})
	}
}
