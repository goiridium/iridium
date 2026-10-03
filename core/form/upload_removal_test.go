package form_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type removalHarness struct {
	rows       []lockedAttachmentModel
	uploads    *promotionFileDriver
	resolvable *form.FormResolvable[lockedAttachmentModel]
	mux        *http.ServeMux
	checkpoint *form.FormConcrete
	cookies    []*http.Cookie
}

func newRemovalHarness(t *testing.T) *removalHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[lockedAttachmentModel]()
	viewdefaults.RegisterDefaultViews()
	h := &removalHarness{
		rows:    []lockedAttachmentModel{{ID: 1, Name: "old", Document: "stored-1"}},
		uploads: newPromotionFileDriver(),
		mux:     http.NewServeMux(),
	}
	h.uploads.storage["stored-1"] = &files.FileReadData{}
	definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&h.rows, nil)).
		FEID("attachment").
		Operation("edit").
		Schema(
			components.NewInputResolvable[lockedAttachmentModel, string]("Name"),
			components.NewFileUploadResolvable[lockedAttachmentModel]("Document", h.uploads).Path("documents"),
		)
	h.resolvable = form.NewFormResolvable("attachments/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	initial := httptest.NewRequest(http.MethodGet, "/attachments/1/form", nil)
	initial.SetPathValue("id", "1")
	h.checkpoint, h.cookies = renderStatefulFormRequest(t, h.resolvable, initial)
	return h
}

// remove is what the uploader sends when the user removes a file.
func (h *removalHarness) remove(t *testing.T, fileID string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField(form.StateFieldName, h.checkpoint.StateTokenStr); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("Name", "old"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/attachments/1/form/upload?feid=attachment&_method=DELETE&id="+fileID, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Upload-File-Name", "Document")
	for _, cookie := range h.cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	h.mux.ServeHTTP(response, request)
	return response
}

func (h *removalHarness) save(t *testing.T, document string) *httptest.ResponseRecorder {
	t.Helper()
	request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/attachments/1/form/action?feid=attachment", h.checkpoint, h.cookies, "",
		url.Values{"Name": {"new"}, "Document": {document}}, []string{"Name", "Document"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/attachments/1/edit")
	response := httptest.NewRecorder()
	h.mux.ServeHTTP(response, request)
	return response
}

// Removing the record's stored file in the uploader deleted it from storage
// at once, before the form was saved: leaving the form (or a save that
// failed) left the record pointing at a file that no longer existed. The
// file is now deleted only once the record no longer references it.
func TestRemovingAStoredUploadWaitsForTheSave(t *testing.T) {
	t.Run("removed, then the form is left", func(t *testing.T) {
		h := newRemovalHarness(t)
		if response := h.remove(t, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("remove: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if _, ok := h.uploads.storage["stored-1"]; !ok || h.rows[0].Document != "stored-1" {
			t.Fatalf("the record still references stored-1 but the file is gone (deleted %v)", h.uploads.deleted)
		}
	})
	t.Run("removed, then saved without it", func(t *testing.T) {
		h := newRemovalHarness(t)
		if response := h.remove(t, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("remove: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if response := h.save(t, ""); response.Code != http.StatusOK {
			t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if h.rows[0].Document != "" {
			t.Fatalf("saved %+v; want the attachment cleared", h.rows[0])
		}
		if _, ok := h.uploads.storage["stored-1"]; ok {
			t.Fatal("the file the saved record no longer references was kept")
		}
	})
	t.Run("saved with the file kept", func(t *testing.T) {
		h := newRemovalHarness(t)
		if response := h.save(t, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if _, ok := h.uploads.storage["stored-1"]; !ok || len(h.uploads.deleted) != 0 {
			t.Fatalf("a kept attachment was deleted (deleted %v)", h.uploads.deleted)
		}
	})
}

// A stored file that left storage (deleted by hand, or by another process)
// made its record unsaveable: every save answered 400 "This form can no
// longer be continued", whether the reference was posted or left out. The
// record's own reference is now kept as it is; removing it still clears it,
// and a missing id the record doesn't hold is still refused.
func TestARecordWhoseStoredFileLeftStorageCanStillBeSaved(t *testing.T) {
	for name, tc := range map[string]struct {
		submitted url.Values
		status    int
		document  string
	}{
		"its reference posted":       {submitted: url.Values{"Name": {"new"}, "Document": {"stored-1"}}, status: http.StatusOK, document: "stored-1"},
		"the field left out":         {submitted: url.Values{"Name": {"new"}}, status: http.StatusOK, document: "stored-1"},
		"its reference removed":      {submitted: url.Values{"Name": {"new"}, "Document": {""}}, status: http.StatusOK, document: ""},
		"another missing id refused": {submitted: url.Values{"Name": {"new"}, "Document": {"stored-9"}}, status: http.StatusBadRequest, document: "stored-1"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newRemovalHarness(t)
			delete(h.uploads.storage, "stored-1")

			request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/attachments/1/form/action?feid=attachment", h.checkpoint, h.cookies, "",
				tc.submitted, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/attachments/1/edit")
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, request)

			if response.Code != tc.status || h.rows[0].Document != tc.document {
				t.Fatalf("status %d %q, saved %+v; want status %d and Document %q", response.Code, firstBodyLine(response.Body.String()), h.rows[0], tc.status, tc.document)
			}
			wantName := "old"
			if tc.status == http.StatusOK {
				wantName = "new"
			}
			if h.rows[0].Name != wantName {
				t.Fatalf("saved %+v; want Name %q", h.rows[0], wantName)
			}
		})
	}
}
