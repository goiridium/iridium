package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type statusLine struct {
	Status string
}

type statusLinesModel struct {
	ID    uint
	Title string
	Lines []statusLine
}

// A select used to drop a value no longer among its options by setting its
// own value through its data path ("Lines[0].Status"), which is not a path
// through the form tree, so inside a repeater the Set failed its assert and
// the request panicked whenever internal asserts were on. It now keeps such a
// value (and refuses it on save); rendering and a live request inside a
// repeater must still not panic.
func TestSelectInARepeaterKeepsAValueNotInItsOptions(t *testing.T) {
	configureStatefulForms(t)
	config.Config.EnableInternalAsserts = true
	batch.RegisterUserType[statusLinesModel]()
	viewdefaults.RegisterDefaultViews()

	rows := []statusLinesModel{{ID: 1, Title: "t", Lines: []statusLine{{Status: "retired"}}}}
	definition := form.NewForm[statusLinesModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("lines").
		Operation("edit").
		Schema(
			components.NewInputResolvable[statusLinesModel, string]("Title").Live(),
			repeater.NewRepeaterResolvable[statusLinesModel]("Lines").
				Schema(components.NewSelectResolvable[statusLinesModel, string]("Status").
					Options([]collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}})),
		)
	resolvable := form.NewFormResolvable("lines/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	var checkpoint *form.FormConcrete
	var cookies []*http.Cookie
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("rendering the form panicked: %v", recovered)
			}
		}()
		initial := httptest.NewRequest(http.MethodGet, "/lines/1/form", nil)
		initial.SetPathValue("id", "1")
		checkpoint, cookies = renderStatefulFormRequest(t, resolvable, initial)
	}()

	request := statefulFormRequest[statusLinesModel](t, http.MethodPost, "/lines/1/form/live?feid=lines", checkpoint, cookies, "",
		url.Values{"Title": {"changed"}}, []string{"Title"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("X-Iridium-Field", "Title")
	response := httptest.NewRecorder()
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("a live request panicked: %v", recovered)
			}
		}()
		mux.ServeHTTP(response, request)
	}()
	if response.Code != http.StatusOK {
		t.Fatalf("live request: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
}
