package form_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type viewableModel struct {
	ID   uint
	Name string
}

type viewHarness struct {
	rows       []viewableModel
	hooks      atomic.Int32
	resolvable *form.FormResolvable[viewableModel]
	mux        *http.ServeMux
}

func newViewHarness(t *testing.T) *viewHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[viewableModel]()
	viewdefaults.RegisterDefaultViews()
	h := &viewHarness{rows: []viewableModel{{ID: 1, Name: "shown"}}, mux: http.NewServeMux()}
	count := func(*ctxForm.FormSubmit[viewableModel]) error {
		h.hooks.Add(1)
		return nil
	}
	definition := form.NewForm[viewableModel](slicedriver.NewSliceDriver(&h.rows, nil)).
		FEID("viewable").
		Operation(enum.FormOperationView.String()).
		BeforeAction(count).
		Action(count).
		AfterAction(count).
		Schema(components.NewInputResolvable[viewableModel, string]("Name").Live())
	h.resolvable = form.NewFormResolvable("viewable/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

// A form with the view operation renders every field disabled and no submit
// button, and it can share its definition, Action included, with the edit
// page. Its action and live routes refuse a submission, as a disabled form's
// do: before, anyone who could open the view page ran the form's
// BeforeAction, Action (ctx.Save unless the app gives another) and
// AfterAction by posting the checkpoint the page gave them.
func TestViewFormRefusesSubmissions(t *testing.T) {
	for name, route := range map[string]struct{ path, trigger string }{
		"action": {"/viewable/1/form/action", ""},
		"live":   {"/viewable/1/form/live", "Name"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newViewHarness(t)
			request := httptest.NewRequest(http.MethodGet, "/viewable/1/form", nil)
			request.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, h.resolvable, request)

			// What a browser sends: disabled inputs are never submitted.
			body := url.Values{form.StateFieldName: {checkpoint.StateTokenStr}}
			post := httptest.NewRequest(http.MethodPost, route.path+"?feid=viewable", bytes.NewBufferString(body.Encode()))
			post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			post.Header.Set("HX-Request", "true")
			post.Header.Set("HX-Current-URL", "/viewable/1/view")
			if route.trigger != "" {
				post.Header.Set("X-Iridium-Field", route.trigger)
			}
			for _, cookie := range cookies {
				post.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, post)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("%s of a view form: status %d, body %q", name, response.Code, firstBodyLine(response.Body.String()))
			}
			if ran := h.hooks.Load(); ran != 0 {
				t.Fatalf("%s of a view form ran %d of its action hooks", name, ran)
			}
		})
	}
}
