package form_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: a Required upload field that is still empty accepts its
// first upload (the field's own rules must not block the upload route), on
// a create form and on an edit form whose record has no file yet.
func TestReviewerRequiredUploadAcceptsTheFirstFile(t *testing.T) {
	for _, operation := range []string{"create", "edit"} {
		t.Run(operation, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			rows := []ruledUploadModel{{ID: 1}}
			field := components.NewFileUploadResolvable[ruledUploadModel]("Document", uploads).Path("documents").Required()
			definition := form.NewForm[ruledUploadModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("ruled").
				Operation(operation).
				Schema(field)
			slug, target, id := "ruled", "/ruled/form/upload?feid=ruled", ""
			if operation == "edit" {
				slug, target, id = "ruled/{id}", "/ruled/1/form/upload?feid=ruled", "1"
			}
			resolvable := form.NewFormResolvable(slug, definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			path := "/ruled/form"
			if id != "" {
				path = "/ruled/1/form"
			}
			initial := httptest.NewRequest(http.MethodGet, path, nil)
			if id != "" {
				initial.SetPathValue("id", id)
			}
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			response := postUpload(t, mux, target, id, checkpoint, cookies, "report.pdf")
			t.Logf("upload: status %d %q, processed %v", response.Code, firstBodyLine(response.Body.String()), uploads.processed)
			if response.Code != http.StatusOK || len(uploads.processed) != 1 {
				t.Fatalf("a Required upload field refused its first file")
			}
		})
	}
}
