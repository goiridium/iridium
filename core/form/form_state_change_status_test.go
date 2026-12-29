package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type lockableModel struct {
	ID   uint
	Name string
}

type lockableHarness struct {
	rows       []lockableModel
	locked     atomic.Bool
	resolvable *form.FormResolvable[lockableModel]
	mux        *http.ServeMux
}

func newLockableHarness(t *testing.T) *lockableHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[lockableModel]()
	viewdefaults.RegisterDefaultViews()
	h := &lockableHarness{rows: []lockableModel{{ID: 1, Name: "draft"}}, mux: http.NewServeMux()}
	definition := form.New[lockableModel](slicedriver.New(&h.rows, nil)).
		ID("lockable").
		Operation("edit").
		DisabledFn(func(*ctxform.FormSubmit[lockableModel]) (bool, error) { return h.locked.Load(), nil }).
		Schema(fields.NewInput[lockableModel]("Name").Live())
	h.resolvable = form.NewFormResolvable("lockable/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

// post sends the form as the browser holds it, with no unsaved change. A
// non-empty trigger makes it a live update from that field.
func (h *lockableHarness) post(t *testing.T, path, trigger string, checkpoint *form.FormConcrete, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	request := statefulFormRequest[lockableModel](t, http.MethodPost, path+"?feid=lockable", checkpoint, cookies, "", url.Values{"Name": {"draft"}}, nil, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/lockable/1/edit")
	if trigger != "" {
		request.Header.Set("X-Iridium-Field", trigger)
	}
	response := httptest.NewRecorder()
	h.mux.ServeHTTP(response, request)
	return response
}

func (h *lockableHarness) render(t *testing.T) (*form.FormConcrete, []*http.Cookie) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/lockable/1/form", nil)
	request.SetPathValue("id", "1")
	return renderStatefulFormRequest(t, h.resolvable, request)
}

// A form whose DisabledFn turns true while it is open (the record was
// approved or locked meanwhile) answered its next request with a 500 when the
// body held no unsaved change, as after an accepted live update: the refresh
// UpdateByFEID sends, a live update and a submit. The refresh now renders the
// form disabled; a live update or a submit is refused like any stale form.
func TestFormDisabledWhileOpenIsNotAServerError(t *testing.T) {
	t.Run("refresh", func(t *testing.T) {
		h := newLockableHarness(t)
		checkpoint, cookies := h.render(t)
		h.locked.Store(true)

		refreshed := h.post(t, "/lockable/1/form", "", checkpoint, cookies)
		if refreshed.Code != http.StatusOK {
			t.Fatalf("refresh of a form that became disabled: status %d, body %q", refreshed.Code, firstBodyLine(refreshed.Body.String()))
		}
		if strings.Contains(refreshed.Body.String(), "ir-btn-primary") {
			t.Fatal("the refreshed disabled form still offers its submit button")
		}
	})
	for name, route := range map[string]struct{ path, trigger string }{
		"live":   {"/lockable/1/form/live", "Name"},
		"action": {"/lockable/1/form/action", ""},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLockableHarness(t)
			checkpoint, cookies := h.render(t)
			h.locked.Store(true)

			response := h.post(t, route.path, route.trigger, checkpoint, cookies)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("%s of a form that became disabled: status %d, body %q", name, response.Code, firstBodyLine(response.Body.String()))
			}
			if h.rows[0].Name != "draft" {
				t.Fatalf("a disabled form saved: %+v", h.rows[0])
			}
		})
	}
}

// A record deleted while its edit form is open made the form's next refresh,
// live update or submit answer 500 with the driver's lookup error, while
// opening the form for it answers 404.
func TestRecordDeletedWhileFormIsOpenAnswersNotFound(t *testing.T) {
	for name, route := range map[string]struct{ path, trigger string }{
		"refresh": {"/lockable/1/form", ""},
		"live":    {"/lockable/1/form/live", "Name"},
		"action":  {"/lockable/1/form/action", ""},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLockableHarness(t)
			checkpoint, cookies := h.render(t)
			h.rows = h.rows[:0]

			response := h.post(t, route.path, route.trigger, checkpoint, cookies)
			if response.Code != http.StatusNotFound {
				t.Fatalf("%s after the record was deleted: status %d, body %q", name, response.Code, firstBodyLine(response.Body.String()))
			}
			// The page is still there, with the form on it.
			if got := firstBodyLine(response.Body.String()); got != "This record no longer exists. It may have been deleted." {
				t.Errorf("%s after the record was deleted says %q", name, got)
			}
		})
	}
}
