package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	coreDriver "github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type formRouteTestModel struct {
	ID string
}

func TestResolvableFormDataRouteIncludesFormSuffixAndRecordID(t *testing.T) {
	definition := form.NewForm[formRouteTestModel](nil)
	resolvable := form.NewFormResolvable("records/{id}", definition)
	ctx := ctxForm.NewFormSubmitContextWithTargetID[formRouteTestModel](
		httptest.NewRequest(http.MethodGet, "/records/42/form", nil),
		httptest.NewRecorder(),
		nil,
		"edit",
		"42",
		nil,
	)

	_, _, dataRoute, err := resolvable.ResolveSlugs(ctx)
	if err != nil {
		t.Fatalf("resolve form routes: %v", err)
	}
	if dataRoute != "/records/42/form" {
		t.Fatalf("expected record form data route, got %q", dataRoute)
	}
}

func TestResolvableFormRoutesIncludeAncestorAndNamedRecordParameters(t *testing.T) {
	definition := form.NewForm[formRouteTestModel](nil)
	resolvable := form.NewFormResolvable("campuses/{campus}/buildings/{building}/rooms/{room}/edit", definition)
	resolvable.SetRecordParam("room")
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.SetPathValue("campus", "2")
	request.SetPathValue("building", "8")
	ctx := ctxForm.NewFormSubmitContextWithTargetID[formRouteTestModel](
		request,
		httptest.NewRecorder(),
		nil,
		"edit",
		"5",
		nil,
	)
	ctx.RecordParamStr = "room"

	actionRoute, liveRoute, dataRoute, err := resolvable.ResolveSlugs(ctx)
	if err != nil {
		t.Fatalf("resolve form routes: %v", err)
	}
	if want := "/campuses/2/buildings/8/rooms/5/edit/form/action"; actionRoute != want {
		t.Fatalf("action route = %q, want %q", actionRoute, want)
	}
	if want := "/campuses/2/buildings/8/rooms/5/edit/form/live"; liveRoute != want {
		t.Fatalf("live route = %q, want %q", liveRoute, want)
	}
	if want := "/campuses/2/buildings/8/rooms/5/edit/form"; dataRoute != want {
		t.Fatalf("data route = %q, want %q", dataRoute, want)
	}
}

func TestFormRouteReturnsNotFoundForInvalidRelationshipScope(t *testing.T) {
	batch.RegisterUserType[formRouteTestModel]()
	viewdefaults.RegisterDefaultViews()
	definition := form.NewForm[formRouteTestModel](nil).
		DriverFn(func(*ctxDriver.Resolve) (coreDriver.IDriver[formRouteTestModel], error) {
			return nil, &routes.ParameterError{Name: "campus", Err: errors.New("value is missing")}
		})
	resolvable := form.NewFormResolvable("campuses/{campus}/rooms/{room}/edit", definition)
	resolvable.SetRecordParam("room")
	request := httptest.NewRequest(http.MethodGet, "/campuses/9/rooms/4/edit/form", nil)
	request.SetPathValue("campus", "9")
	request.SetPathValue("room", "4")
	response := httptest.NewRecorder()

	form.RunRoute(resolvable).ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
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
	resolvable := form.NewFormResolvable("modal/{id}", definition)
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
