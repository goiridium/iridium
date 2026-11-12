package form_test

import (
	"bytes"
	"mime/multipart"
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
	"github.com/goiridium/iridium/network/wrapper"
)

// A submission giving a single-file upload field (without Multiple) two file
// references is refused before the action runs: the form state takes one
// value for a single field. A Multiple field saves both.
func TestSingleUploadFieldRefusesSeveralFilesOnSave(t *testing.T) {
	for name, tc := range map[string]struct {
		multiple bool
		accepted bool
	}{
		"single field, two files":   {multiple: false, accepted: false},
		"multiple field, two files": {multiple: true, accepted: true},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[attachmentModel]()
			viewdefaults.RegisterDefaultViews()
			uploads := newPromotionFileDriver("upload-1", "upload-2")
			single := components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents")
			var document field.IFormFieldResolvable[attachmentModel] = single
			if tc.multiple {
				document = single.Multiple()
			}
			ran := false
			definition := form.NewForm[attachmentModel](nil).
				FEID("attachment").
				Operation("create").
				Schema(document).
				Action(func(ctx *ctxForm.FormSubmit[attachmentModel]) error {
					ran = true
					return nil
				})
			resolvable := form.NewFormResolvable("attachments", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments/form", nil))
			request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments/form/action?feid=attachment", checkpoint, cookies, "",
				url.Values{"Document": {"upload-1", "upload-2"}}, []string{"Document"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/attachments/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || !ran {
					t.Fatalf("status %d, action ran %v; want the two files saved", response.Code, ran)
				}
				return
			}
			if response.Code < http.StatusBadRequest || response.Code >= http.StatusInternalServerError || ran {
				t.Fatalf("status %d, action ran %v; want the submission refused with nothing saved", response.Code, ran)
			}
		})
	}
}

// An upload request carrying several files for a single-file field reached
// the driver: the built-in local driver refuses more than one itself, but a
// custom driver stored them all, for a field meant to hold one file. The
// upload route now refuses the request before the driver sees it.
func TestSingleUploadFieldRefusesSeveralFilesInOneUpload(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[ruledUploadModel]()
	viewdefaults.RegisterDefaultViews()

	uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
	definition := form.NewForm[ruledUploadModel](nil).
		FEID("single-upload").
		Operation("create").
		Schema(components.NewFileUploadResolvable[ruledUploadModel]("Document", uploads).Path("documents"))
	resolvable := form.NewFormResolvable("single-upload", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/single-upload/form", nil))

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField(form.StateFieldName, checkpoint.StateTokenStr); err != nil {
		t.Fatal(err)
	}
	for _, filename := range []string{"a.pdf", "b.pdf"} {
		part, err := writer.CreateFormFile("Document", filename)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte("%PDF-1.4 content"))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/single-upload/form/upload?feid=single-upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Upload-File-Name", "Document")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || len(uploads.processed) != 0 {
		t.Fatalf("status %d, processed %v; want 400 before the driver stores anything", response.Code, uploads.processed)
	}
}

// A Multiple upload's value was string-typed, as a single upload's is, so a
// typed callback saw only its first file. Multiple makes it a []string.
func TestMultipleUploadTypedCallbacksSeeEveryFile(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[attachmentModel]()
	viewdefaults.RegisterDefaultViews()
	uploads := newPromotionFileDriver("upload-1", "upload-2")
	var seen []string
	definition := form.NewForm[attachmentModel](nil).
		FEID("attachments-typed").
		Operation("create").
		Schema(components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents").Multiple().
			MutateStateBeforeValidateAs(func(state []string, ctx *ctxForm.Field[attachmentModel]) ([]string, error) {
				seen = state
				return state, nil
			})).
		Action(func(ctx *ctxForm.FormSubmit[attachmentModel]) error { return nil })
	resolvable := form.NewFormResolvable("attachments-typed", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments-typed/form", nil))
	request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments-typed/form/action?feid=attachments-typed", checkpoint, cookies, "",
		url.Values{"Document": {"upload-1", "upload-2"}}, []string{"Document"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/attachments-typed/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, firstBodyLine(response.Body.String()))
	}
	if len(seen) != 2 || seen[0] != "upload-1" || seen[1] != "upload-2" {
		t.Fatalf("the typed callback saw %q, want both files", seen)
	}
}
