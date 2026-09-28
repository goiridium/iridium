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

type lineBreakNotesModel struct {
	ID    uint
	Name  string
	Notes string
}

// Forms post as multipart/form-data, and browsers send every line break of a
// textarea as CRLF there, while the stored value usually has LF. The server
// saw a changed value: a read-only multi-line textarea failed every save.
func TestTextAreaLineBreaksFromTheBrowser(t *testing.T) {
	const stored = "line one\nline two"
	for name, tc := range map[string]struct {
		readOnly  bool
		posted    string
		wantCode  int
		wantNotes string
	}{
		"read-only, unchanged":             {readOnly: true, posted: "line one\r\nline two", wantCode: http.StatusOK, wantNotes: stored},
		"writable, unchanged":              {posted: "line one\r\nline two", wantCode: http.StatusOK, wantNotes: stored},
		"writable, edited":                 {posted: "line one\r\nline 2", wantCode: http.StatusOK, wantNotes: "line one\nline 2"},
		"read-only, changed is refused":    {readOnly: true, posted: "line one\r\nline 2", wantCode: http.StatusBadRequest, wantNotes: stored},
		"read-only, joined lines refused":  {readOnly: true, posted: "line oneline two", wantCode: http.StatusBadRequest, wantNotes: stored},
		"read-only, lone carriage returns": {readOnly: true, posted: "line one\rline two", wantCode: http.StatusOK, wantNotes: stored},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lineBreakNotesModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []lineBreakNotesModel{{ID: 1, Name: "old", Notes: stored}}
			notes := components.NewTextAreaResolvable[lineBreakNotesModel, string]("Notes")
			if tc.readOnly {
				notes = notes.ReadOnly()
			}
			definition := form.NewForm[lineBreakNotesModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("notes").
				Operation("edit").
				Schema(components.NewInputResolvable[lineBreakNotesModel, string]("Name"), notes)
			resolvable := form.NewFormResolvable("notes/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/notes/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := statefulFormRequest[lineBreakNotesModel](t, http.MethodPost, "/notes/1/form/action?feid=notes", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Notes": {tc.posted}}, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/notes/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != tc.wantCode || rows[0].Notes != tc.wantNotes {
				t.Fatalf("status %d %q, Notes %q; want status %d, Notes %q", response.Code, firstBodyLine(response.Body.String()), rows[0].Notes, tc.wantCode, tc.wantNotes)
			}
		})
	}
}

// A textarea's maxlength counts a line break as one character in the browser,
// but the posted value carries CRLF: the server counted two and refused a
// value the field had allowed.
func TestTextAreaLengthCountsLineBreaksAsTheBrowserDoes(t *testing.T) {
	for name, tc := range map[string]struct {
		posted    string
		wantCode  int
		wantNotes string
	}{
		"at the limit":   {posted: "a\r\nb\r\nc\r\nd\r\ne", wantCode: http.StatusOK, wantNotes: "a\nb\nc\nd\ne"},
		"over the limit": {posted: "a\r\nb\r\nc\r\nd\r\nef", wantCode: http.StatusUnprocessableEntity, wantNotes: "old"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lineBreakNotesModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []lineBreakNotesModel{{ID: 1, Name: "old", Notes: "old"}}
			definition := form.NewForm[lineBreakNotesModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("notes").
				Operation("edit").
				Schema(
					components.NewInputResolvable[lineBreakNotesModel, string]("Name"),
					components.NewTextAreaResolvable[lineBreakNotesModel, string]("Notes").MaxLength(9),
				)
			resolvable := form.NewFormResolvable("notes/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/notes/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := statefulFormRequest[lineBreakNotesModel](t, http.MethodPost, "/notes/1/form/action?feid=notes", checkpoint, cookies, "",
				url.Values{"Notes": {tc.posted}}, []string{"Notes"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/notes/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != tc.wantCode || rows[0].Notes != tc.wantNotes {
				t.Fatalf("status %d, Notes %q; want status %d, Notes %q", response.Code, rows[0].Notes, tc.wantCode, tc.wantNotes)
			}
		})
	}
}
