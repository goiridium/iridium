package form_test

import (
	"net/http"
	"net/http/httptest"
	"os"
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

// With the local driver and the default MaxFilenameLength of 250, a name the
// limit allows could not always be stored: the file is written as
// "<uuid>_<name>", and a name over 218 bytes exceeded the 255-byte file name
// limit. The limit counted bytes while the uploader counts characters, and a
// refused upload answered "Bad request" instead of saying why.
func TestUploadFilenamesWithinTheLimitAreStored(t *testing.T) {
	for name, tc := range map[string]struct {
		filename string
		accepted bool
	}{
		"230 ASCII characters":                 {filename: strings.Repeat("a", 226) + ".pdf", accepted: true},
		"94 characters, 274 bytes":             {filename: strings.Repeat("文", 90) + ".pdf", accepted: true},
		"251 characters, over the field limit": {filename: strings.Repeat("b", 247) + ".pdf", accepted: false},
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

			response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, tc.filename)
			if !tc.accepted {
				if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "250") {
					t.Fatalf("status %d %q; want 400 with the name length message", response.Code, firstBodyLine(response.Body.String()))
				}
				return
			}
			if response.Code != http.StatusOK {
				t.Fatalf("%d bytes, %d characters: status %d %q; want it stored", len(tc.filename), len([]rune(tc.filename)), response.Code, firstBodyLine(response.Body.String()))
			}
			var stored []string
			_ = filepath.Walk(filepath.Join(root, "tmp"), func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					stored = append(stored, filepath.Base(path))
				}
				return nil
			})
			if len(stored) != 1 || !strings.HasSuffix(stored[0], ".pdf") || len(stored[0]) > 255 {
				t.Fatalf("stored %q; want one file keeping its extension within 255 bytes", stored)
			}
		})
	}
}
