package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// newCustomActionRemovalHarness is newRemovalHarness with the form's action
// storing the record through its own code, as an app's custom action does.
func newCustomActionRemovalHarness(t *testing.T, store func(rows []lockedAttachmentModel, model lockedAttachmentModel) error) *removalHarness {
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
	h.resolvable = form.NewFormResolvable("attachments/{id}", definition).
		Action(func(ctx *ctxForm.FormSubmit[lockedAttachmentModel]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			return store(h.rows, *model)
		})
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	initial := httptest.NewRequest(http.MethodGet, "/attachments/1/form", nil)
	initial.SetPathValue("id", "1")
	h.checkpoint, h.cookies = renderStatefulFormRequest(t, h.resolvable, initial)
	return h
}

// A custom action that stores the record through its own code left the
// request's copy of the record as loaded, still holding a file the user
// removed: the file was kept, and nothing ever referenced it again. The
// record is now read again before the removed files are judged.
func TestCustomActionStoringTheRecordFreesRemovedUploads(t *testing.T) {
	t.Run("stored without the file", func(t *testing.T) {
		h := newCustomActionRemovalHarness(t, func(rows []lockedAttachmentModel, model lockedAttachmentModel) error {
			rows[0].Name, rows[0].Document = model.Name, model.Document
			return nil
		})
		if response := h.remove(t, "stored-1"); response.Code != http.StatusOK {
			t.Fatalf("remove: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if response := h.save(t, ""); response.Code != http.StatusOK {
			t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
		}
		if _, ok := h.uploads.storage["stored-1"]; ok {
			t.Fatal("the file the stored record no longer references was kept")
		}
	})
	t.Run("not stored", func(t *testing.T) {
		h := newCustomActionRemovalHarness(t, func([]lockedAttachmentModel, lockedAttachmentModel) error {
			return nil
		})
		h.remove(t, "stored-1")
		h.save(t, "")
		if _, ok := h.uploads.storage["stored-1"]; !ok {
			t.Fatal("a file the record still references was deleted")
		}
	})
	t.Run("store failed", func(t *testing.T) {
		h := newCustomActionRemovalHarness(t, func([]lockedAttachmentModel, lockedAttachmentModel) error {
			return errors.New("database unavailable")
		})
		h.remove(t, "stored-1")
		h.save(t, "")
		if _, ok := h.uploads.storage["stored-1"]; !ok {
			t.Fatal("a failed action deleted a file the record still references")
		}
	})
}
