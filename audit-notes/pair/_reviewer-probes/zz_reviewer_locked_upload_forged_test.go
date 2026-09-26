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
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: a locked upload field must not accept a forged new upload
// or another record's stored file.
func TestReviewerLockedUploadFieldRefusesForgedReferences(t *testing.T) {
	for lockName, lock := range map[string]func(*lockedUpload) *lockedUpload{
		"disabled":  func(f *lockedUpload) *lockedUpload { return f.Disabled() },
		"read-only": func(f *lockedUpload) *lockedUpload { return f.ReadOnly() },
		"hidden":    func(f *lockedUpload) *lockedUpload { return f.Hidden() },
	} {
		for forgedName, forged := range map[string]string{"new upload": "temp-1", "other record's file": "stored-2"} {
			t.Run(lockName+"/"+forgedName, func(t *testing.T) {
				configureStatefulForms(t)
				batch.RegisterUserType[lockedAttachmentModel]()
				viewdefaults.RegisterDefaultViews()

				uploads := newPromotionFileDriver("temp-1")
				uploads.storage["stored-1"] = &files.FileReadData{}
				uploads.storage["stored-2"] = &files.FileReadData{}
				rows := []lockedAttachmentModel{
					{ID: 1, Name: "old", Document: "stored-1"},
					{ID: 2, Name: "other", Document: "stored-2"},
				}
				definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&rows, nil)).
					FEID("locked-upload").
					Operation("edit").
					Schema(
						components.NewInputResolvable[lockedAttachmentModel, string]("Name"),
						lock(components.NewFileUploadResolvable[lockedAttachmentModel]("Document", uploads).Path("documents")),
					)
				resolvable := form.NewFormResolvable("locked-upload/{id}", definition)
				mux := http.NewServeMux()
				form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

				initial := httptest.NewRequest(http.MethodGet, "/locked-upload/1/form", nil)
				initial.SetPathValue("id", "1")
				checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
				request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/locked-upload/1/form/action?feid=locked-upload", checkpoint, cookies, "",
					url.Values{"Name": {"new"}, "Document": {forged}}, []string{"Name", "Document"}, nil)
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-URL", "/locked-upload/1/edit")
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				t.Logf("status %d, saved %+v, temp %d", response.Code, rows[0], len(uploads.temp))
				if rows[0].Document != "stored-1" {
					t.Fatalf("a locked upload field took a forged reference: %+v (status %d)", rows[0], response.Code)
				}
				if _, promoted := uploads.storage["temp-1"]; promoted {
					t.Fatalf("a forged upload was promoted into storage (status %d)", response.Code)
				}
			})
		}
	}
}
