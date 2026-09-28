package form_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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

// Reviewer probe: with the real local driver, the temporary-upload limits
// (count and directory size) and the storage count are checked on every
// upload, but uploads go into <tmp>/<path>/.drafts/<draft>/ while the check
// lists <tmp>/<path>/ (files only), so a draft's own uploads are never counted.
func TestReviewerTempLimitsCountTheDraftsUploads(t *testing.T) {
	type configure func(*components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string]
	for name, tc := range map[string]struct {
		configure configure
		max       int
	}{
		"TempMaxFileCount(1)": {func(f *components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string] {
			return f.TempMaxFileCount(1)
		}, 1},
		"TempMaxDirSize(20 bytes), 16-byte files": {func(f *components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string] {
			return f.TempMaxDirSize(20)
		}, 1},
		"StorageMaxFileCount(1) (temp count 3)": {func(f *components.FileUploadResolvable[ruledUploadModel, string]) *components.FileUploadResolvable[ruledUploadModel, string] {
			return f.StorageMaxFileCount(1)
		}, 3},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			root := t.TempDir()
			driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
			rows := []ruledUploadModel{{ID: 1}}
			field := tc.configure(components.NewFileUploadResolvable[ruledUploadModel]("Document", driver).Path("documents").Multiple())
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

			var codes []int
			for i := 0; i < 5; i++ {
				response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, fmt.Sprintf("report-%d.pdf", i))
				codes = append(codes, response.Code)
			}
			var stored []string
			_ = filepath.Walk(filepath.Join(root, "tmp"), func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					rel, _ := filepath.Rel(root, path)
					stored = append(stored, rel)
				}
				return nil
			})
			t.Logf("statuses %v; temporary files on disk: %d (first: %v)", codes, len(stored), firstOf(stored))
			accepted := 0
			for _, code := range codes {
				if code == http.StatusOK {
					accepted++
				}
			}
			if accepted > tc.max {
				t.Errorf("one draft stored %d temporary uploads, limit %d: statuses %v", len(stored), tc.max, codes)
			}
		})
	}
}

func firstOf(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
