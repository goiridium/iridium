package form_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: with the default MaxFilenameLength (250) and the real local
// driver, a name the limit allows should be stored (not a 500), and a name
// FilePond allows (it counts characters) should not be refused for its bytes.
func TestReviewerUploadFilenameLengths(t *testing.T) {
	for name, filename := range map[string]string{
		"230 ASCII characters (within 250)":       strings.Repeat("a", 226) + ".pdf",
		"90 CJK characters (270 bytes, 94 chars)": strings.Repeat("文", 90) + ".pdf",
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			root := t.TempDir()
			driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
			rows := []ruledUploadModel{{ID: 1}}
			field := components.NewFileUploadResolvable[ruledUploadModel]("Document", driver).Path("documents").Multiple()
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
			response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, filename)
			t.Logf("%d bytes, %d characters: status %d %q", len(filename), len([]rune(filename)), response.Code, firstBodyLine(response.Body.String()))
			if response.Code != http.StatusOK {
				t.Errorf("a name within the field's 250-character limit was refused: status %d", response.Code)
			}
		})
	}
}
