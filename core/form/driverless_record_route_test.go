package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type rejection struct {
	Reason string
	Notify bool
}

// A row action can ask for something that isn't the row ("Reject", with a
// reason): its modal form has no driver, though its route names the row. The
// form looked the row up anyway and answered 500, "cannot refresh a form
// record without a driver", so the modal never opened. It opens like a new
// form, its live updates and its submit go through, and its callbacks learn
// the row from the route.
func TestAFormWithoutADriverOpensOnARecordRoute(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rejection]()
	viewdefaults.RegisterDefaultViews()

	var liveRecord, saved *rejection
	var rejectedID string
	definition := form.New[rejection](nil).ID("reject").Schema(
		fields.NewInput[rejection]("Reason").DefaultValue("out of stock").Live().
			AfterStateUpdated(func(reason string, ctx *ctxform.Field[rejection]) (string, error) {
				record, err := ctx.Record()
				liveRecord = record
				return reason, err
			}),
		fields.NewSwitch[rejection]("Notify").DefaultValue(true),
	).Action(func(ctx *ctxform.FormSubmit[rejection]) error {
		model, err := ctx.FormModel()
		saved, rejectedID = model, ctx.GetRecordID()
		return err
	})
	resolvable := form.NewFormResolvable("rows/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	open := httptest.NewRequest(http.MethodGet, "/rows/7/form", nil)
	open.SetPathValue("id", "7")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)
	for _, field := range checkpoint.FieldsArr {
		want := map[string]string{"Reason": "out of stock", "Notify": "true"}[field.GetFormName()]
		if got := strings.Join(field.GetValue(), ","); got != want {
			t.Errorf("%s opens with %q, want its default %q", field.GetFormName(), got, want)
		}
	}

	for _, step := range []string{"live", "action"} {
		request := statefulFormRequest[rejection](t, http.MethodPost, "/rows/7/form/"+step+"?feid=reject", checkpoint, cookies, "",
			url.Values{"Reason": {"damaged"}}, []string{"Reason"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("X-Iridium-Field", "Reason")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("the %s request answered %d: %q", step, response.Code, firstBodyLine(response.Body.String()))
		}
	}
	if liveRecord != nil {
		t.Errorf("a callback was given the record %+v, but the form has no driver to load one", liveRecord)
	}
	if want := (rejection{Reason: "damaged", Notify: true}); saved == nil || *saved != want || rejectedID != "7" {
		t.Fatalf("the action got %+v for record %q, want %+v for record 7", saved, rejectedID, want)
	}
}
