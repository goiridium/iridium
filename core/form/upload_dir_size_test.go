package form_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Every upload field had a 100 MB storage directory limit by default,
// measured over the directory every record and field with the same path
// shares: once other records' files reached it, every upload was refused for
// everyone. The limit is now an opt-in quota.
func TestUploadStorageDirectoryLimitIsOptIn(t *testing.T) {
	const big = 200 * 1024 * 1024
	for name, tc := range map[string]struct {
		limit    int64
		stored   int64
		accepted bool
	}{
		"no limit, 200 MB already stored": {limit: 0, stored: big, accepted: true},
		"a limit the stored files exceed": {limit: 1000, stored: 2000, accepted: false},
		"a limit the stored files fit in": {limit: 1000, stored: 100, accepted: true},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			uploads.storage["other-1"] = &files.FileReadData{Name: "other.pdf", Extension: ".pdf", Size: tc.stored}
			rows := []ruledUploadModel{{ID: 1}}
			field := components.NewFileUploadResolvable[ruledUploadModel]("Document", uploads).Path("documents")
			if tc.limit > 0 {
				field = field.StorageMaxDirSize(tc.limit)
			}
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

			response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, "report.pdf")
			if accepted := response.Code == http.StatusOK && len(uploads.processed) == 1; accepted != tc.accepted {
				t.Fatalf("status %d, processed %v; want accepted %v", response.Code, uploads.processed, tc.accepted)
			}
		})
	}
}
