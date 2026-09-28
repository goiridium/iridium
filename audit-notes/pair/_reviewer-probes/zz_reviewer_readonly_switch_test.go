package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvSwitchModel struct {
	ID     uint
	Name   string
	Active bool
}

type rvNotesModel struct {
	ID    uint
	Name  string
	Notes string
}

// Reviewer probe: the textarea view writes the value right after `<textarea>`,
// and the HTML parser drops one leading newline there, so a browser posts
// "notes" for a stored "\nnotes".
func TestReviewerTextAreaLeadingNewline(t *testing.T) {
	for name, readOnly := range map[string]bool{"writable": false, "read-only": true} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvNotesModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvNotesModel{{ID: 1, Name: "old", Notes: "\nnotes"}}
			notes := components.NewTextAreaResolvable[rvNotesModel, string]("Notes")
			if readOnly {
				notes = notes.ReadOnly()
			}
			definition := form.NewForm[rvNotesModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("notes").
				Operation("edit").
				Schema(components.NewInputResolvable[rvNotesModel, string]("Name"), notes)
			resolvable := form.NewFormResolvable("notes/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/notes/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[rvNotesModel](t, http.MethodPost, "/notes/1/form/action?feid=notes", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Notes": {"notes"}}, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/notes/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d body %q rows %+v", response.Code, firstBodyLine(response.Body.String()), rows)
			if response.Code != http.StatusOK || rows[0].Name != "new" || rows[0].Notes != "\nnotes" {
				t.Fatalf("status %d, rows %+v; want the save to go through and Notes unchanged", response.Code, rows)
			}
		})
	}
}

// Reviewer probe: `readonly` does not apply to a checkbox, so a read-only
// switch still toggles in the browser. What does the server answer to the
// post a browser sends after the user flips it?
func TestReviewerReadOnlySwitchFlippedInTheBrowser(t *testing.T) {
	for name, tc := range map[string]struct {
		stored bool
		posted []string
	}{
		"not flipped":                      {false, []string{"false"}},
		"flipped (old markup)":             {false, []string{"true", "false"}},
		"checked, new markup hidden only":  {true, []string{"true"}},
		"checked, old markup both inputs":  {true, []string{"true", "false"}},
	} {
		active := tc.posted
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvSwitchModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvSwitchModel{{ID: 1, Name: "old", Active: tc.stored}}
			definition := form.NewForm[rvSwitchModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("switch").
				Operation("edit").
				Schema(
					components.NewInputResolvable[rvSwitchModel, string]("Name"),
					components.NewSwitchResolvable[rvSwitchModel, bool]("Active").ReadOnly(),
				)
			resolvable := form.NewFormResolvable("switch/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/switch/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[rvSwitchModel](t, http.MethodPost, "/switch/1/form/action?feid=switch", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Active": active}, []string{"Name", "Active"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/switch/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d body %q rows %+v", response.Code, firstBodyLine(response.Body.String()), rows)
			if response.Code != http.StatusOK || rows[0].Name != "new" || rows[0].Active != tc.stored {
				t.Fatalf("status %d, rows %+v; want the save to go through and Active to stay %t", response.Code, rows, tc.stored)
			}
		})
	}
}
