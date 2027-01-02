package pages_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"
)

// A page with RecordParam told its Authorize check that the record's ID was
// the {id} of its route: on a page nested beneath a record page, the parent's
// ID, so a check by ID let the wrong records through.
func TestAuthorizeReadsTheIDOfTheRecordParam(t *testing.T) {
	batch.RegisterUserType[accessRecord]()
	defaults.RegisterDefaultViews()
	parents := []accessRecord{{ID: 1, Name: "North"}}
	children := []accessRecord{{ID: 1, Name: "Ours"}, {ID: 2, Name: "Theirs"}}
	var ids, params []string
	child := pages.NewPanelFormRecordPage("Edit", "/{id}/edit", form.New[accessRecord](slicedriver.New(&children, nil))).
		RecordParam("room").
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /notes", func(http.ResponseWriter, *http.Request) {})
		}).
		Authorize(func(ctx *ctxpanel.PanelPageRecord[accessRecord]) (auth.Response, error) {
			ids, params = append(ids, ctx.GetRecordID()), append(params, ctx.Param("id"))
			return auth.AllowIf(ctx.GetRecordID() == "1"), nil
		})
	parent := pages.NewPanelFormRecordPage("View", "/{id}", form.New[accessRecord](slicedriver.New(&parents, nil))).
		NestedPages("rooms", child)
	parent.CompileRoute("campuses")
	mux := http.NewServeMux()
	parent.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for target, want := range map[string]int{
		"/campuses/1/rooms/1/edit/notes": http.StatusOK,
		"/campuses/1/rooms/2/edit/notes": http.StatusForbidden,
	} {
		ids, params = nil, nil
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != want {
			t.Errorf("%s answered %d, want %d; the check read the record's ID as %q", target, response.Code, want, ids)
		}
		if len(params) == 0 || params[0] != "1" {
			t.Errorf("%s: the check read the campus as %q, want 1", target, params)
		}
	}
}
