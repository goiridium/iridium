package form_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: type rules are checked against stored files as well as the
// new upload, so a stored file that fails them blocks every new upload.
func TestReviewerTypeRulesCheckOnlyTheNewUpload(t *testing.T) {
	for name, tc := range map[string]struct {
		configure func(*components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string]
		stored    map[string]*files.FileReadData
		document  string
	}{
		// Another record's (or another field's) file in the shared directory.
		"built-in AllowedExtensions, another record's .png in the directory": {
			configure: func(f *components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string] {
				return f.AllowedExtensions([]string{".pdf"})
			},
			stored:   map[string]*files.FileReadData{"other-1": {Name: "photo.png", Extension: ".png", MIME: "image/png"}},
			document: "",
		},
		// This record's own file from before the rule was tightened.
		"FileRules AllowedExtensions, this record's older .docx": {
			configure: func(f *components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string] {
				return f.FileRules(rules.AllowedExtensions([]string{".pdf"}))
			},
			stored:   map[string]*files.FileReadData{"old-1": {Name: "old.docx", Extension: ".docx", MIME: "application/zip"}},
			document: "old-1",
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			for id, file := range tc.stored {
				uploads.storage[id] = file
			}
			rows := []ruledUploadModel{{ID: 1, Document: tc.document}}
			field := tc.configure(components.NewFileUploadResolvable[ruledUploadModel]("Document", uploads).Path("documents").Multiple())
			definition := form.NewForm[ruledUploadModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("ruled").
				Operation("edit").
				Schema(field)
			resolvable := form.NewFormResolvable("ruled/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/ruled/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField(form.StateFieldName, checkpoint.StateTokenStr); err != nil {
				t.Fatal(err)
			}
			part, err := writer.CreateFormFile("Document", "report.pdf")
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write([]byte("%PDF-1.4 content"))
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/ruled/1/form/upload?feid=ruled", &body)
			request.SetPathValue("id", "1")
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.Header.Set("Upload-File-Name", "Document")
			for _, cookie := range cookies {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("upload report.pdf: status %d body %q processed %v", response.Code, firstBodyLine(response.Body.String()), uploads.processed)
			if response.Code != http.StatusOK || len(uploads.processed) != 1 {
				t.Fatalf("a PDF the rule allows was refused because of a stored file")
			}
		})
	}
}
