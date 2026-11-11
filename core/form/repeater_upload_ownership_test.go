package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type attachmentRow struct {
	Doc string
}

type attachmentRowsModel struct {
	ID    uint
	Title string
	Items []attachmentRow
}

// A stored file in a repeater row was accepted only at the exact row it
// was loaded from ("Items[0].Doc"). Moving rows (reordering, or removing one
// above) moves their files to other indexes, and the save answered 400
// "This form can no longer be continued" for the record's own files. A
// stored file is now accepted in any row of the same repeater field; a file
// the record does not hold is still refused.
func TestRepeaterRowsKeepTheirStoredFilesWhenMoved(t *testing.T) {
	for name, tc := range map[string]struct {
		first, second string
		// gone is deleted from storage after the form is shown.
		gone     string
		accepted bool
	}{
		"rows swapped":              {first: "stored-2", second: "stored-1", accepted: true},
		"another record's file":     {first: "stored-9", second: "stored-2", accepted: false},
		"rows unchanged (baseline)": {first: "stored-1", second: "stored-2", accepted: true},
		// What an upload the user emptied sends: the row's file is cleared.
		"a row's file cleared": {first: "", second: "stored-2", accepted: true},
		// The record's own file that left storage is kept, in any row.
		"a row's file left storage":               {first: "stored-2", second: "stored-1", gone: "stored-1", accepted: true},
		"another record's file that left storage": {first: "stored-9", second: "stored-2", gone: "stored-9", accepted: false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[attachmentRowsModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := newPromotionFileDriver()
			for _, id := range []string{"stored-1", "stored-2", "stored-9"} {
				uploads.storage[id] = &files.FileReadData{}
			}
			rows := []attachmentRowsModel{{ID: 1, Title: "t", Items: []attachmentRow{{Doc: "stored-1"}, {Doc: "stored-2"}}}}
			definition := form.NewForm[attachmentRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("rows").
				Operation("edit").
				Schema(
					components.NewInputResolvable[attachmentRowsModel, string]("Title"),
					repeater.NewRepeaterResolvable[attachmentRowsModel]("Items").
						Schema(components.NewFileUploadResolvable[attachmentRowsModel]("Doc", uploads).Path("documents")),
				)
			resolvable := form.NewFormResolvable("rows/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/rows/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			delete(uploads.storage, tc.gone)

			request := statefulFormRequest[attachmentRowsModel](t, http.MethodPost, "/rows/1/form/action?feid=rows", checkpoint, cookies, "",
				url.Values{"Title": {"changed"}, "Items[0].Doc": {tc.first}, "Items[1].Doc": {tc.second}}, []string{"Title"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/rows/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || rows[0].Items[0].Doc != tc.first || rows[0].Items[1].Doc != tc.second {
					t.Fatalf("status %d %q, items %+v; want the rows saved as %s, %s", response.Code, firstBodyLine(response.Body.String()), rows[0].Items, tc.first, tc.second)
				}
				return
			}
			if response.Code != http.StatusBadRequest || rows[0].Title != "t" {
				t.Fatalf("status %d, rows %+v; want the forged file refused", response.Code, rows[0])
			}
		})
	}
}
