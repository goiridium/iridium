package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/network/wrapper"
)

// An upload field never ran its field rules: its resolver skipped the
// validation every other field runs, so a Required upload could be left
// empty and Rules/ValidateFn were ignored.
func TestUploadFieldRunsItsRules(t *testing.T) {
	type configure func(*components.FileUploadResolvable[attachmentModel, string]) field.IFormFieldResolvable[attachmentModel]
	required := func(f *components.FileUploadResolvable[attachmentModel, string]) field.IFormFieldResolvable[attachmentModel] {
		return f.Required()
	}
	atMostOne := func(f *components.FileUploadResolvable[attachmentModel, string]) field.IFormFieldResolvable[attachmentModel] {
		return f.Multiple().Rules(rules.ArrayMaxCount(1))
	}
	for name, tc := range map[string]struct {
		configure configure
		posted    []string
		accepted  bool
	}{
		"required, no file":      {configure: required, posted: nil, accepted: false},
		"required, a file":       {configure: required, posted: []string{"upload-1"}, accepted: true},
		"at most one, two files": {configure: atMostOne, posted: []string{"upload-1", "upload-2"}, accepted: false},
		"at most one, one file":  {configure: atMostOne, posted: []string{"upload-1"}, accepted: true},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[attachmentModel]()
			viewdefaults.RegisterDefaultViews()
			uploads := newPromotionFileDriver("upload-1", "upload-2")
			ran := false
			definition := form.NewForm[attachmentModel](nil).
				FEID("attachment").
				Operation("create").
				Schema(tc.configure(components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents"))).
				Action(func(ctx *ctxForm.FormSubmit[attachmentModel]) error {
					ran = true
					return nil
				})
			resolvable := form.NewFormResolvable("attachments", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments/form", nil))
			request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments/form/action?feid=attachment", checkpoint, cookies, "",
				url.Values{"Document": tc.posted}, []string{"Document"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/attachments/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || !ran {
					t.Fatalf("posted %q: status %d %q, action ran %v; want it accepted", tc.posted, response.Code, firstBodyLine(response.Body.String()), ran)
				}
				return
			}
			if response.Code != http.StatusUnprocessableEntity || ran {
				t.Fatalf("posted %q: status %d, action ran %v; want a validation failure", tc.posted, response.Code, ran)
			}
		})
	}
}
