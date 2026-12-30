package form_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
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
	definition := form.New[lockedAttachmentModel](slicedriver.New(&h.rows, nil)).
		ID("attachment").
		Operation("edit").
		Schema(
			fields.NewInput[lockedAttachmentModel]("Name"),
			fields.NewFileUpload[lockedAttachmentModel]("Document", h.uploads).Path("documents"),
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

type goneAttachmentModel struct {
	ID       uint
	Name     string
	Document string
	Avatar   string
}

type goneUpload = fields.FileUploadResolvable[goneAttachmentModel]

// A stored file deleted on disk while the form showed it could not be
// removed: the uploader's removal answered 400 ("Error during remove") and
// the save kept the reference. The record's own file is now removed like a
// stored one (nothing to delete), so the save clears it. Every other id, and
// a locked field, is still refused.
func TestRemovingARecordsFileThatLeftStorage(t *testing.T) {
	open := func(f *goneUpload) *goneUpload { return f }
	for name, tc := range map[string]struct {
		lock   func(*goneUpload) *goneUpload
		id     string
		status int
	}{
		"the record's own file":         {lock: open, id: "stored-1", status: http.StatusOK},
		"another field's file":          {lock: open, id: "avatar-1", status: http.StatusBadRequest},
		"another record's file":         {lock: open, id: "stored-2", status: http.StatusBadRequest},
		"a forged id":                   {lock: open, id: "forged-1", status: http.StatusBadRequest},
		"own file of a disabled field":  {lock: func(f *goneUpload) *goneUpload { return f.Disabled() }, id: "stored-1", status: http.StatusBadRequest},
		"own file of a read-only field": {lock: func(f *goneUpload) *goneUpload { return f.ReadOnly() }, id: "stored-1", status: http.StatusBadRequest},
		"own file of a hidden field":    {lock: func(f *goneUpload) *goneUpload { return f.Hidden() }, id: "stored-1", status: http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[goneAttachmentModel]()
			viewdefaults.RegisterDefaultViews()

			// Every referenced file has left storage.
			uploads := newPromotionFileDriver()
			rows := []goneAttachmentModel{
				{ID: 1, Name: "old", Document: "stored-1", Avatar: "avatar-1"},
				{ID: 2, Name: "other", Document: "stored-2"},
			}
			definition := form.New[goneAttachmentModel](slicedriver.New(&rows, nil)).
				ID("gone").
				Operation("edit").
				Schema(
					fields.NewInput[goneAttachmentModel]("Name"),
					tc.lock(fields.NewFileUpload[goneAttachmentModel]("Document", uploads).Path("documents")),
					fields.NewFileUpload[goneAttachmentModel]("Avatar", uploads).Path("documents"),
				)
			resolvable := form.NewFormResolvable("gone/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/gone/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField(form.StateFieldName, checkpoint.StateTokenStr); err != nil {
				t.Fatal(err)
			}
			if err := writer.WriteField("Name", "old"); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			remove := httptest.NewRequest(http.MethodPost, "/gone/1/form/upload?feid=gone&_method=DELETE&id="+tc.id, &body)
			remove.Header.Set("Content-Type", writer.FormDataContentType())
			remove.Header.Set("Upload-File-Name", "Document")
			for _, cookie := range cookies {
				remove.AddCookie(cookie)
			}
			removed := httptest.NewRecorder()
			mux.ServeHTTP(removed, remove)
			if removed.Code != tc.status || len(uploads.deleted) != 0 {
				t.Fatalf("remove %s: status %d %q, deleted %v; want status %d and nothing deleted", tc.id, removed.Code, firstBodyLine(removed.Body.String()), uploads.deleted, tc.status)
			}
			if tc.status != http.StatusOK {
				return
			}

			// The save that follows the removal clears the reference.
			save := statefulFormRequest[goneAttachmentModel](t, http.MethodPost, "/gone/1/form/action?feid=gone", checkpoint, cookies, "",
				url.Values{"Name": {"new"}, "Document": {""}}, []string{"Name", "Document"}, nil)
			save.Header.Set("HX-Request", "true")
			save.Header.Set("HX-Current-URL", "/gone/1/edit")
			saved := httptest.NewRecorder()
			mux.ServeHTTP(saved, save)
			if saved.Code != http.StatusOK || rows[0].Document != "" || rows[0].Avatar != "avatar-1" || rows[1].Document != "stored-2" {
				t.Fatalf("save: status %d %q, rows %+v; want record 1's Document cleared and the rest kept", saved.Code, firstBodyLine(saved.Body.String()), rows)
			}
		})
	}
}

// A form whose model comes from FillModel, with no driver (a settings page,
// say), refused to remove the file that model holds: the upload route took
// the form for one with no record, so the file wasn't the record's own. The
// removal answered 400 ("Error during remove"), and the uploader listed the
// old file beside the one replacing it.
func TestAFormFilledByFillModelRemovesItsStoredFile(t *testing.T) {
	type harness struct {
		uploads    *promotionFileDriver
		saved      []string
		mux        *http.ServeMux
		checkpoint *form.FormConcrete
		cookies    []*http.Cookie
	}
	setUp := func(t *testing.T) *harness {
		configureStatefulForms(t)
		batch.RegisterUserType[lockedAttachmentModel]()
		viewdefaults.RegisterDefaultViews()
		h := &harness{uploads: newPromotionFileDriver("upload-2"), mux: http.NewServeMux()}
		h.uploads.storage["stored-1"] = &files.FileReadData{}
		definition := form.New[lockedAttachmentModel](nil).
			ID("settings").
			FillModel(func(*ctxform.FormSubmit[lockedAttachmentModel]) (*lockedAttachmentModel, error) {
				return &lockedAttachmentModel{Name: "settings", Document: "stored-1"}, nil
			}).
			Schema(
				fields.NewInput[lockedAttachmentModel]("Name"),
				fields.NewFileUpload[lockedAttachmentModel]("Document", h.uploads).Path("documents"),
			).
			Action(func(ctx *ctxform.FormSubmit[lockedAttachmentModel]) error {
				model, err := ctx.FormModel()
				if err != nil {
					return err
				}
				h.saved = append(h.saved, model.Document)
				return nil
			})
		resolvable := form.NewFormResolvable("settings", definition)
		form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(h.mux))
		h.checkpoint, h.cookies = renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/settings/form", nil))
		return h
	}
	remove := func(t *testing.T, h *harness, fileID string) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if err := writer.WriteField(form.StateFieldName, h.checkpoint.StateTokenStr); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/settings/form/upload?feid=settings&_method=DELETE&id="+fileID, &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.Header.Set("Upload-File-Name", "Document")
		for _, cookie := range h.cookies {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		h.mux.ServeHTTP(response, request)
		return response
	}
	save := func(t *testing.T, h *harness, document string) *httptest.ResponseRecorder {
		t.Helper()
		request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/settings/form/action?feid=settings", h.checkpoint, h.cookies, "",
			url.Values{"Name": {"settings"}, "Document": {document}}, []string{"Document"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/settings")
		response := httptest.NewRecorder()
		h.mux.ServeHTTP(response, request)
		return response
	}

	t.Run("removed", func(t *testing.T) {
		h := setUp(t)
		if response := remove(t, h, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("remove: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
	})
	t.Run("removed, then saved with a new file", func(t *testing.T) {
		h := setUp(t)
		if response := remove(t, h, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("remove: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if response := save(t, h, "upload-2"); response.Code != http.StatusOK {
			t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if len(h.saved) != 1 || h.saved[0] != "upload-2" {
			t.Fatalf("saved %v; want the new file", h.saved)
		}
	})
	t.Run("saved with the file kept", func(t *testing.T) {
		h := setUp(t)
		if response := save(t, h, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if len(h.saved) != 1 || h.saved[0] != "stored-1" {
			t.Fatalf("saved %v; want the stored file", h.saved)
		}
	})
	t.Run("someone else's file is still refused", func(t *testing.T) {
		h := setUp(t)
		h.uploads.storage["stored-other"] = &files.FileReadData{}
		if response := remove(t, h, "stored-other"); response.Code != http.StatusBadRequest {
			t.Fatalf("remove another record's file: status %d; want 400", response.Code)
		}
	})
}
