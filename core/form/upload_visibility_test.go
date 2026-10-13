package form_test

import (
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

// loadableFileDriver serves a stored file's contents.
type loadableFileDriver struct{ *promotionFileDriver }

func (d loadableFileDriver) Load(w http.ResponseWriter, _ *http.Request, fileID, _ string) error {
	_, err := w.Write([]byte("contents of " + fileID))
	return err
}

// Visibility promised that a user who fails it can't open or download a file,
// but the callback was never called: the upload route served every stored
// file the record referenced. It now refuses the files Visibility turns down.
func TestUploadVisibilityRefusesDownloadsItTurnsDown(t *testing.T) {
	for name, visible := range map[string]bool{"visible": true, "not visible": false} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lockedAttachmentModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []lockedAttachmentModel{{ID: 1, Name: "old", Document: "stored-1"}}
			uploads := loadableFileDriver{newPromotionFileDriver()}
			uploads.storage["stored-1"] = &files.FileReadData{}
			asked := ""
			definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("attachment").
				Operation("edit").
				Schema(components.NewFileUploadResolvable[lockedAttachmentModel]("Document", uploads).Path("documents").
					Visibility(func(_ *ctxForm.Field[lockedAttachmentModel], fileUID string) bool {
						asked = fileUID
						return visible
					}))
			resolvable := form.NewFormResolvable("attachments/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/attachments/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := httptest.NewRequest(http.MethodGet, "/attachments/1/form/upload?feid=attachment&id=stored-1", nil)
			request.Header.Set("Upload-File-Name", "Document")
			request.Header.Set("X-Iridium-State", checkpoint.StateTokenStr)
			for _, cookie := range cookies {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			want := http.StatusOK
			if !visible {
				want = http.StatusForbidden
			}
			if response.Code != want {
				t.Fatalf("loading the file: status %d, want %d (%q)", response.Code, want, firstBodyLine(response.Body.String()))
			}
			if served := response.Body.String() == "contents of stored-1"; served != visible {
				t.Fatalf("served the file: %v, want %v", served, visible)
			}
			if asked != "stored-1" {
				t.Fatalf("Visibility was asked about %q, want stored-1", asked)
			}
		})
	}
}
