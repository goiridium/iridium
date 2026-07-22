package form

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/network/wrapper"
)

type formRouteTestModel struct {
	ID string
}

func (m formRouteTestModel) GetID() string {
	return m.ID
}

func (m *formRouteTestModel) SetID(id string) {
	m.ID = id
}

func TestRegisterRoutesConstrainFormRouteMethods(t *testing.T) {
	registrations := map[string]func(*FormResolvable[formRouteTestModel], wrapper.IMux){
		"default view": RegisterRoutes[formRouteTestModel],
		"custom view": func(form *FormResolvable[formRouteTestModel], mux wrapper.IMux) {
			RegisterRoutesWithView(form, mux, "custom-view")
		},
	}

	for name, register := range registrations {
		t.Run(name, func(t *testing.T) {
			form := &FormResolvable[formRouteTestModel]{
				FormRoute:       "/test-form",
				LiveRoute:       "/test-form/live",
				ActionRoute:     "/test-form/action",
				FileUploadRoute: "/test-form/upload",
			}
			mux := http.NewServeMux()
			register(form, wrapper.NewGeneralMux(mux))

			requests := []struct {
				method string
				path   string
			}{
				{method: http.MethodPost, path: form.FormRoute},
				{method: http.MethodGet, path: form.LiveRoute},
				{method: http.MethodGet, path: form.ActionRoute},
				{method: http.MethodPut, path: form.FileUploadRoute},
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
