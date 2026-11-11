package form_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// newUndeletableHarness builds an edit form whose upload field isn't
// deletable: through Deletable(false) when static, else DeletableFn.
func newUndeletableHarness(t *testing.T, static bool) *removalHarness {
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
	upload := components.NewFileUploadResolvable[lockedAttachmentModel]("Document", h.uploads).Path("documents")
	if static {
		upload = upload.Deletable(false)
	} else {
		upload = upload.DeletableFn(func(*ctxForm.Field[lockedAttachmentModel]) bool { return false })
	}
	definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&h.rows, nil)).
		FEID("attachment").
		Operation("edit").
		Schema(
			components.NewInputResolvable[lockedAttachmentModel, string]("Name"),
			upload,
		)
	h.resolvable = form.NewFormResolvable("attachments/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	initial := httptest.NewRequest(http.MethodGet, "/attachments/1/form", nil)
	initial.SetPathValue("id", "1")
	h.checkpoint, h.cookies = renderStatefulFormRequest(t, h.resolvable, initial)
	return h
}

// Deletable and DeletableFn were stored on an upload field but never read:
// the uploader always offered to remove a stored file, and a save could drop
// it. A field that isn't deletable now tells the uploader so, and both the
// removal and a save without the file are refused; the record keeps it.
// Deletable(false) does the same without a callback; Deletable only turned it
// on.
func TestAnUploadFieldThatIsNotDeletableKeepsItsStoredFiles(t *testing.T) {
	for name, static := range map[string]bool{"DeletableFn(false)": false, "Deletable(false)": true} {
		t.Run(name, func(t *testing.T) {
			testAnUndeletableUploadKeepsItsStoredFiles(t, newUndeletableHarness(t, static))
		})
	}
}

func testAnUndeletableUploadKeepsItsStoredFiles(t *testing.T, h *removalHarness) {
	for _, f := range h.checkpoint.FieldsArr {
		if upload, ok := f.(*components.FileUploadConcrete); ok && upload.DeletableBool {
			t.Fatal("the resolved upload field is deletable")
		}
	}

	if response := h.remove(t, "stored-1"); response.Code != http.StatusBadRequest {
		t.Fatalf("removing a stored file: status %d, want 400", response.Code)
	}
	if response := h.save(t, ""); response.Code == http.StatusOK {
		t.Fatalf("a save without the stored file was accepted: %q", firstBodyLine(response.Body.String()))
	}
	if h.rows[0].Document != "stored-1" || len(h.uploads.deleted) != 0 {
		t.Fatalf("record %+v, deleted %v; want the stored file kept", h.rows[0], h.uploads.deleted)
	}

	// Saving with the file kept still works.
	if response := h.save(t, "stored-1"); response.Code != http.StatusOK {
		t.Fatalf("a save keeping the file: status %d %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if h.rows[0].Name != "new" || h.rows[0].Document != "stored-1" {
		t.Fatalf("saved %+v; want the new name and the kept file", h.rows[0])
	}
}
