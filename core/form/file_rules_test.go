package form_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type ruledUploadModel struct {
	ID       uint
	Document string
}

// recordingUploadDriver stores each upload it is asked to process as a
// temporary file of the draft.
type recordingUploadDriver struct {
	*promotionFileDriver
	processed []string
}

func (d *recordingUploadDriver) ProcessForOwner(uploads []*files.FileMetadata, _ string, _ string) (string, error) {
	for _, upload := range uploads {
		d.processed = append(d.processed, upload.FilenameUnsafe)
	}
	id := "upload-" + strconv.Itoa(len(d.processed))
	d.temp[id] = &files.FileReadData{}
	return id, nil
}

// An upload field's FileRules (the developer's allowed types, sizes and
// counts) were stored and never read: any file was accepted. The upload
// route now refuses a file they reject before the driver stores it.
func TestUploadFieldEnforcesItsFileRules(t *testing.T) {
	for name, tc := range map[string]struct {
		filename string
		accepted bool
	}{
		"a file the rules allow":  {"report.pdf", true},
		"a file the rules refuse": {"tool.exe", false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			definition := form.NewForm[ruledUploadModel](nil).
				FEID("ruled-uploads").
				Operation("create").
				Schema(components.NewFileUploadResolvable[ruledUploadModel]("Document", uploads).
					Path("documents").
					FileRules(rules.AllowedExtensions([]string{".pdf"})))
			resolvable := form.NewFormResolvable("ruled-uploads", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/ruled-uploads/form", nil))

			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField(form.StateFieldName, checkpoint.StateTokenStr); err != nil {
				t.Fatal(err)
			}
			part, err := writer.CreateFormFile("Document", tc.filename)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write([]byte("%PDF-1.4 content"))
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/ruled-uploads/form/upload?feid=ruled-uploads", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.Header.Set("Upload-File-Name", "Document")
			for _, cookie := range cookies {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || len(uploads.processed) != 1 {
					t.Fatalf("status %d, processed %v; want the upload accepted", response.Code, uploads.processed)
				}
				return
			}
			if response.Code != http.StatusBadRequest || len(uploads.processed) != 0 {
				t.Fatalf("status %d, processed %v; want the upload refused before it is stored", response.Code, uploads.processed)
			}
		})
	}
}
