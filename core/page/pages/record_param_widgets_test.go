package pages_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/network/wrapper"
)

type campusRecord struct {
	ID   uint
	Name string
}

// A form widget on a page with RecordParam opened the record of the {id} in
// its route: on a page nested beneath a record page, the one with the parent's
// ID. Who could open room 3 of campus 1 could read and save room 1 that way.
func TestAFormWidgetOpensTheRecordOfItsPage(t *testing.T) {
	batch.RegisterUserType[accessRecord]()
	defaults.RegisterDefaultViews()
	configureFormState(t)
	campuses := []campusRecord{{ID: 1, Name: "North campus"}, {ID: 3, Name: "South campus"}}
	rooms := []accessRecord{{ID: 1, Name: "Room one"}, {ID: 2, Name: "Room two"}, {ID: 3, Name: "Room three"}}
	roomForm := func() *form.FormDefinitionResolvable[accessRecord] {
		return form.New[accessRecord](slicedriver.New(&rooms, nil)).Operation("edit").
			Schema(fields.NewInput[accessRecord]("Name"))
	}
	campusForm := func() *form.FormDefinitionResolvable[campusRecord] {
		return form.New[campusRecord](slicedriver.New(&campuses, nil)).Operation("edit").
			Schema(fields.NewInput[campusRecord]("Name"))
	}
	room := pages.NewPanelFormRecordPage("Edit", "/{id}/rooms/{other}", roomForm()).
		RecordParam("room").
		HeaderWidgets(formwidget.New("above", roomForm())).
		FooterWidgets(
			formwidget.New("below", roomForm()),
			formwidget.New("campus", campusForm()),
			formwidget.New("other", roomForm()).RecordParam("other"),
			formwidget.New("first", roomForm()).RecordParam("id"),
		)
	campus := pages.NewPanelFormRecordPage("View", "/{id}", campusForm()).NestedPages("rooms", room)
	campus.CompileRoute("campuses")
	mux := http.NewServeMux()
	campus.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for widget, want := range map[string]string{
		"above":  "Room three",
		"below":  "Room three",
		"campus": "North campus", // for the parent's model, so its record
		"other":  "Room two",     // told which
		"first":  "Room one",
	} {
		response := httptest.NewRecorder()
		target := "/campuses/1/rooms/3/rooms/2/" + widget + "/form"
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != http.StatusOK {
			t.Errorf("GET %s answered %d, want 200", target, response.Code)
		}
		for _, name := range []string{"North campus", "South campus", "Room one", "Room two", "Room three"} {
			if shown := strings.Contains(response.Body.String(), name); shown != (name == want) {
				t.Errorf("the form in widget %q shows %q: %v, want it to show %q", widget, name, shown, want)
			}
		}
	}
}

// On a page whose route names its record and has no {id}, the form in such a
// widget opened empty, and its save added a room. A form that is to add one has
// the operation "create".
func TestAFormWidgetSavesTheRecordOfItsPage(t *testing.T) {
	batch.RegisterUserType[accessRecord]()
	defaults.RegisterDefaultViews()
	configureFormState(t)
	var rooms []accessRecord
	roomForm := func() *form.FormDefinitionResolvable[accessRecord] {
		return form.New[accessRecord](slicedriver.New(&rooms, nil)).Schema(fields.NewInput[accessRecord]("Name"))
	}
	room := pages.NewPanelFormRecordPage("Edit", "/{id}", roomForm()).RecordParam("room").
		FooterWidgets(formwidget.New("rename", roomForm()), formwidget.New("add", roomForm().Operation("create")))
	room.CompileRoute("rooms")
	mux := http.NewServeMux()
	room.RegisterRoutes(wrapper.NewGeneralMux(mux))

	for widget, want := range map[string][]accessRecord{
		"rename": {{ID: 1, Name: "Room one"}, {ID: 3, Name: "Lab"}},
		"add":    {{ID: 1, Name: "Room one"}, {ID: 3, Name: "Room three"}, {ID: 4, Name: "Lab"}},
	} {
		rooms = []accessRecord{{ID: 1, Name: "Room one"}, {ID: 3, Name: "Room three"}}
		var cookies []*http.Cookie
		serve := func(method, target string, values url.Values) string {
			request := httptest.NewRequest(method, target, strings.NewReader(values.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request.Header.Set("HX-Request", "true")
			for _, cookie := range cookies {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			cookies = append(cookies, response.Result().Cookies()...)
			if response.Code != http.StatusOK {
				t.Fatalf("%s %s answered %d: %.200s", method, target, response.Code, response.Body)
			}
			return response.Body.String()
		}

		address := "/rooms/3/" + widget + "/form"
		shown := serve(http.MethodGet, address, nil)
		if opened := strings.Contains(shown, "Room three"); opened != (widget == "rename") {
			t.Errorf("the form in widget %q opened room 3: %v", widget, opened)
		}
		state := renderedFormState.FindStringSubmatch(shown)
		if state == nil {
			t.Fatalf("the form in widget %q has no state: %s", widget, shown)
		}
		serve(http.MethodPost, address+"/action", url.Values{
			"Name": {"Lab"}, form.StateFieldName: {html.UnescapeString(state[1])},
		})
		if !slices.Equal(rooms, want) {
			t.Errorf("saving the form in widget %q left the rooms %v, want %v", widget, rooms, want)
		}
	}
}
