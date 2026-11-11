package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/context/ctxForm"
	coredriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type campusRoom struct {
	ID   uint
	Name string
}

// A checkpoint bound the form's route and the record's own ID, while the
// record and its driver come from the whole request: a draft sealed under
// /campuses/1/rooms/5 opened and saved under /campuses/2/rooms/5, another
// campus's room with the same ID. The checkpoint now binds every value of
// the form route's parameters.
func TestCheckpointUnderOneParentRecordDoesNotOpenUnderAnother(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[campusRoom]()
	viewdefaults.RegisterDefaultViews()

	rooms := map[string]*[]campusRoom{
		"1": {{ID: 5, Name: "Hall"}},
		"2": {{ID: 5, Name: "Lab"}},
	}
	definition := form.NewForm[campusRoom](nil).
		DriverFn(func(ctx *ctxDriver.Resolve) (coredriver.IDriver[campusRoom], error) {
			return slicedriver.NewSliceDriver(rooms[ctx.GetRequest().PathValue("campus")], nil), nil
		}).
		FEID("room").
		Operation("edit").
		Schema(components.NewInputResolvable[campusRoom, string]("Name"))
	resolvable := form.NewFormResolvable("campuses/{campus}/rooms/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[campusRoom]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/campuses/1/rooms/5/form", nil)
	initial.SetPathValue("campus", "1")
	initial.SetPathValue("id", "5")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	save := func(campus string) *httptest.ResponseRecorder {
		request := statefulFormRequest[campusRoom](t, http.MethodPost, "/campuses/"+campus+"/rooms/5/form/action?feid=room", checkpoint, cookies, "",
			url.Values{"Name": {"Renamed"}}, []string{"Name"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/campuses/"+campus+"/rooms/5/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	if response := save("2"); response.Code == http.StatusOK || (*rooms["2"])[0].Name != "Lab" {
		t.Fatalf("campus 1's draft posted under campus 2: status %d, campus 2's room %q; want it refused", response.Code, (*rooms["2"])[0].Name)
	}
	if response := save("1"); response.Code != http.StatusOK || (*rooms["1"])[0].Name != "Renamed" {
		t.Fatalf("the draft under its own campus: status %d %q, room %q", response.Code, firstBodyLine(response.Body.String()), (*rooms["1"])[0].Name)
	}
}
