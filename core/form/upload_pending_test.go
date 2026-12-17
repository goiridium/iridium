package form_test

import (
	"bytes"
	"context"
	"html"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// undoingFileDriver records the uploads it was told to delete.
type undoingFileDriver struct {
	*promotionFileDriver
	undone []string
}

func (d *undoingFileDriver) Revert(_ context.Context, fileID, _, _ string) error {
	d.undone = append(d.undone, fileID)
	return nil
}

// uploadedRows is the edit form of a record with two rows, after a live
// request that told it which files the browser holds in them.
type uploadedRows struct {
	mux     *http.ServeMux
	uploads *undoingFileDriver
	cookies []*http.Cookie
	// answer is the form the live request rendered.
	answer string
}

func newUploadedRows(t *testing.T, first, second string) *uploadedRows {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[attachmentRowsModel]()
	viewdefaults.RegisterDefaultViews()

	h := &uploadedRows{mux: http.NewServeMux(), uploads: &undoingFileDriver{promotionFileDriver: newPromotionFileDriver()}}
	h.uploads.storage["stored-1"] = &files.FileReadData{Name: "stored.txt"}
	h.uploads.temp["new-1"] = &files.FileReadData{Name: "new.txt", Size: 7}
	rows := []attachmentRowsModel{{ID: 1, Title: "t", Items: []attachmentRow{{Doc: "stored-1"}, {}}}}
	resolvable := form.NewFormResolvable("rows/{id}", form.New[attachmentRowsModel](slicedriver.New(&rows, nil)).
		ID("rows").
		Operation("edit").
		Schema(
			fields.NewInput[attachmentRowsModel]("Title").Live(),
			repeater.NewRepeater[attachmentRowsModel]("Items").
				Schema(fields.NewFileUpload[attachmentRowsModel]("Doc", h.uploads).Path("documents")),
		))
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(h.mux))
	initial := httptest.NewRequest(http.MethodGet, "/rows/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	h.cookies = cookies

	request := statefulFormRequest[attachmentRowsModel](t, http.MethodPost, "/rows/1/form/live?feid=rows", checkpoint, cookies, "",
		url.Values{"Title": {"changed"}, "Items[0].Doc": {first}, "Items[1].Doc": {second}}, []string{"Title"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/rows/1/edit")
	request.Header.Set("X-Iridium-Field", "Title")
	response := httptest.NewRecorder()
	h.mux.ServeHTTP(response, request)
	h.answer = html.UnescapeString(response.Body.String())
	if response.Code != http.StatusOK {
		t.Fatalf("live edit: status %d, body %q", response.Code, firstBodyLine(h.answer))
	}
	return h
}

// The form described the stored files of a field only. The browser had no
// name for a file it had uploaded but not saved, so a box it built anew (its
// field was hidden, its row duplicated) left the file out, and the next save
// dropped it.
func TestTheFormDescribesUploadsItHasNotStored(t *testing.T) {
	h := newUploadedRows(t, "stored-1", "new-1")
	if want := `data-pending-files="{"new-1":{"Name":"new.txt","Size":7,"MIME":"","Extension":""}}"`; strings.Count(h.answer, want) != 1 {
		t.Errorf("the form doesn't describe the new file once, as %s", want)
	}
	if count := strings.Count(h.answer, "data-pending-files"); count != 1 {
		t.Errorf("%d fields describe files that wait for a save, want 1", count)
	}
}

// The copy of a duplicated row holds the same upload as the row. Undoing it
// in one of them deleted the file, and the save was refused for the other.
func TestUndoingAnUploadKeepsItForAnotherRow(t *testing.T) {
	for name, tc := range map[string]struct {
		second string
		undone []string
	}{
		"held by both rows": {second: "new-1"},
		"held by one row":   {second: "", undone: []string{"new-1"}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newUploadedRows(t, "new-1", tc.second)
			_, token, _ := strings.Cut(h.answer, `name="`+form.StateFieldName+`" value="`)
			token, _, _ = strings.Cut(token, `"`)
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField(form.StateFieldName, token); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/rows/1/form/upload?feid=rows&_method=DELETE&id=new-1", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.Header.Set("Upload-File-Name", "Items[0].Doc")
			for _, cookie := range h.cookies {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, request)

			if response.Code != http.StatusOK || !slices.Equal(h.uploads.undone, tc.undone) {
				t.Fatalf("status %d %q, deleted %v; want %v", response.Code, firstBodyLine(response.Body.String()), h.uploads.undone, tc.undone)
			}
		})
	}
}
