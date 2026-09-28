package form_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvTwoDocsModel struct {
	ID    uint
	Front string
	Back  string
}

func (m rvTwoDocsModel) GetID() uint { return m.ID }

func rvPostUploadTo(t *testing.T, mux http.Handler, target, fieldName string, checkpoint *form.FormConcrete, cookies []*http.Cookie, filename string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField(form.StateFieldName, checkpoint.StateTokenStr); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("%PDF-1.4 content"))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Upload-File-Name", fieldName)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// Reviewer probe: two single-file upload fields in one form share a storage
// Path. Each allows one file; uploading one file to each must be accepted.
func TestReviewerFieldsSharingAPathCountOnlyTheirOwnUploads(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rvTwoDocsModel]()
	viewdefaults.RegisterDefaultViews()

	root := t.TempDir()
	driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
	var rows []rvTwoDocsModel
	definition := form.NewForm[rvTwoDocsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("ids").
		Operation("create").
		Schema(
			components.NewFileUploadResolvable[rvTwoDocsModel]("Front", driver).Path("identity").StorageMaxFileCount(1),
			components.NewFileUploadResolvable[rvTwoDocsModel]("Back", driver).Path("identity").StorageMaxFileCount(1),
		)
	resolvable := form.NewFormResolvable("ids", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/ids/form", nil))

	front := rvPostUploadTo(t, mux, "/ids/form/upload?feid=ids", "Front", checkpoint, cookies, "front.pdf")
	back := rvPostUploadTo(t, mux, "/ids/form/upload?feid=ids", "Back", checkpoint, cookies, "back.pdf")
	t.Logf("Front: %d %q; Back: %d %q", front.Code, firstBodyLine(front.Body.String()), back.Code, firstBodyLine(back.Body.String()))
	if front.Code != http.StatusOK || back.Code != http.StatusOK {
		t.Fatalf("one file per field was refused: Front %d, Back %d", front.Code, back.Code)
	}
}
