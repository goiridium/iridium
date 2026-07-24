package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type formRouteTestModel struct {
	ID string
}

func TestResolvableFormDataRouteIncludesFormSuffixAndRecordID(t *testing.T) {
	definition := form.NewForm[formRouteTestModel](nil)
	resolvable := form.NewResolvableForm("records/{id}", definition)
	ctx := ctxForm.NewFormSubmitContextWithTargetID[formRouteTestModel](
		httptest.NewRequest(http.MethodGet, "/records/42/form", nil),
		httptest.NewRecorder(),
		nil,
		"edit",
		"42",
		nil,
	)

	_, _, dataRoute := resolvable.ResolveSlugs(ctx)
	if dataRoute != "/records/42/form" {
		t.Fatalf("expected record form data route, got %q", dataRoute)
	}
}

func TestModalFormSelfSyncReturnsOnlyTheInnerForm(t *testing.T) {
	batch.RegisterUserType[formRouteTestModel]()
	viewdefaults.RegisterDefaultViews()

	definition := form.NewForm[formRouteTestModel](nil).
		FEID("modal-record-form").
		Fill(func(ctx *ctxForm.FormSubmit[formRouteTestModel]) (url.Values, error) {
			return url.Values{}, nil
		})
	resolvable := form.NewResolvableForm("modal/{id}", definition)
	resolvable.WithModalChrome("Edit record", "")

	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRecorder()
	mux.ServeHTTP(initial, httptest.NewRequest(http.MethodGet, "/modal/42/form", nil))
	if initial.Code != http.StatusOK || !strings.Contains(initial.Body.String(), "data-form-modal") {
		t.Fatalf("expected initial GET to include modal chrome, status=%d body=%q", initial.Code, initial.Body.String())
	}

	refresh := httptest.NewRecorder()
	mux.ServeHTTP(refresh, httptest.NewRequest(http.MethodPost, "/modal/42/form?feid=modal-record-form", nil))
	if refresh.Code != http.StatusOK {
		t.Fatalf("expected self-sync POST to succeed, got %d", refresh.Code)
	}
	if strings.Contains(refresh.Body.String(), "data-form-modal") {
		t.Fatalf("self-sync must not nest modal chrome: %q", refresh.Body.String())
	}
	if !strings.Contains(refresh.Body.String(), `<form id="modal-record-form"`) {
		t.Fatalf("expected self-sync to return the inner form, got %q", refresh.Body.String())
	}
}

func (m formRouteTestModel) GetID() string {
	return m.ID
}

func (m *formRouteTestModel) SetID(id string) {
	m.ID = id
}

func TestRegisterRoutesConstrainFormRouteMethods(t *testing.T) {
	registrations := map[string]func(*form.FormResolvable[formRouteTestModel], wrapper.IMux){
		"default view": form.RegisterRoutes[formRouteTestModel],
		"custom view": func(resolvable *form.FormResolvable[formRouteTestModel], mux wrapper.IMux) {
			form.RegisterRoutesWithView(resolvable, mux, "custom-view")
		},
	}

	for name, register := range registrations {
		t.Run(name, func(t *testing.T) {
			resolvable := &form.FormResolvable[formRouteTestModel]{
				FormRoute:       "/test-form",
				LiveRoute:       "/test-form/live",
				ActionRoute:     "/test-form/action",
				FileUploadRoute: "/test-form/upload",
			}
			mux := http.NewServeMux()
			register(resolvable, wrapper.NewGeneralMux(mux))

			_, pattern := mux.Handler(httptest.NewRequest(http.MethodPost, resolvable.FormRoute, nil))
			if pattern != http.MethodPost+" "+resolvable.FormRoute {
				t.Fatalf("expected form self-sync POST route, got pattern %q", pattern)
			}

			requests := []struct {
				method string
				path   string
			}{
				{method: http.MethodPut, path: resolvable.FormRoute},
				{method: http.MethodGet, path: resolvable.LiveRoute},
				{method: http.MethodGet, path: resolvable.ActionRoute},
				{method: http.MethodPut, path: resolvable.FileUploadRoute},
			}
			for _, request := range requests {
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(request.method, request.path, nil))
				if response.Code != http.StatusMethodNotAllowed {
					t.Fatalf("expected %s %s response %d, got %d", request.method, request.path, http.StatusMethodNotAllowed, response.Code)
				}
			}
		})
	}
}
