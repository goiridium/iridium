package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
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

type saveRulesModel struct {
	ID     uint
	Kind   string
	Loose  string
	Strict string
}

// A save took any upload of the draft at the field's path, and only the
// upload route judged a file by the field's size, type and name limits. A
// file uploaded through a looser field with the same Path, or while the
// values the limits read were looser, was saved into a field that refuses it.
func TestSaveChecksClaimedUploadsAgainstTheFieldsRules(t *testing.T) {
	pdfOnly := []string{".pdf"}
	for name, tc := range map[string]struct {
		strict     func(files.FilePondDriver) *components.FileUploadResolvable[saveRulesModel, string]
		uploadedTo string
		posted     url.Values
	}{
		"another field with the same path": {
			strict: func(driver files.FilePondDriver) *components.FileUploadResolvable[saveRulesModel, string] {
				return components.NewFileUploadResolvable[saveRulesModel]("Strict", driver).AllowedExtensions(pdfOnly)
			},
			uploadedTo: "Loose",
			posted:     url.Values{},
		},
		"limits that read another field": {
			strict: func(driver files.FilePondDriver) *components.FileUploadResolvable[saveRulesModel, string] {
				return components.NewFileUploadResolvable[saveRulesModel]("Strict", driver).
					AllowedExtensionsFn(func(ctx *ctxForm.Field[saveRulesModel]) []string {
						if kind, _ := ctx.GetRaw("Kind"); kind == "strict" {
							return pdfOnly
						}
						return nil
					})
			},
			uploadedTo: "Strict",
			posted:     url.Values{"Kind": {"strict"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[saveRulesModel]()
			viewdefaults.RegisterDefaultViews()

			root := t.TempDir()
			driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
			var rows []saveRulesModel
			ran := false
			definition := form.NewForm[saveRulesModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("save-rules").
				Operation("create").
				Schema(
					components.NewInputResolvable[saveRulesModel, string]("Kind"),
					components.NewFileUploadResolvable[saveRulesModel]("Loose", driver).Path("documents"),
					tc.strict(driver).Path("documents"),
				).
				Action(func(*ctxForm.FormSubmit[saveRulesModel]) error {
					ran = true
					return nil
				})
			resolvable := form.NewFormResolvable("save-rules", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/save-rules/form", nil))

			upload := postUploadFor(t, mux, "/save-rules/form/upload?feid=save-rules", "", tc.uploadedTo, checkpoint, cookies, "report.exe")
			if upload.Code != http.StatusOK {
				t.Fatalf("upload: status %d, body %q", upload.Code, firstBodyLine(upload.Body.String()))
			}
			fileID := strings.TrimSpace(upload.Body.String())

			posted := tc.posted
			posted.Set("Strict", fileID)
			paths := make([]string, 0, len(posted))
			for path := range posted {
				paths = append(paths, path)
			}
			request := statefulFormRequest[saveRulesModel](t, http.MethodPost, "/save-rules/form/action?feid=save-rules", checkpoint, cookies, "",
				posted, paths, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/save-rules/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != http.StatusUnprocessableEntity || ran {
				t.Fatalf("status %d, action ran %v; want a validation failure", response.Code, ran)
			}
			if !strings.Contains(response.Body.String(), ".exe") {
				t.Fatalf("the field shows no extension message: %q", firstBodyLine(response.Body.String()))
			}
			stored, err := driver.ListStorageFiles("documents")
			if err != nil {
				t.Fatal(err)
			}
			if len(stored) != 0 {
				t.Fatalf("the refused upload was stored: %v", stored)
			}
		})
	}
}
