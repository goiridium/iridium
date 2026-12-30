package form_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type ruledUploadModel struct {
	ID       uint
	Document string
}

// recordingUploadDriver stores each upload it is asked to process as a
// temporary file of the draft.
type recordingUploadDriver struct {
	*promotionFileDriver
	processed []string
}

func (d *recordingUploadDriver) Process(_ context.Context, uploads []*files.FileMetadata, _ string, _ string) (string, error) {
	for _, upload := range uploads {
		d.processed = append(d.processed, upload.FilenameUnsafe)
	}
	id := "upload-" + strconv.Itoa(len(d.processed))
	d.temp[id] = &files.FileReadData{}
	return id, nil
}

// postUpload sends one file for the Document field to a form's upload route,
// as FilePond does.
func postUpload(t *testing.T, mux http.Handler, target, id string, checkpoint *form.FormConcrete, cookies []*http.Cookie, filename string) *httptest.ResponseRecorder {
	t.Helper()
	return postUploadFor(t, mux, target, id, "Document", checkpoint, cookies, filename)
}

// postUploadFor sends one file for the named field.
func postUploadFor(t *testing.T, mux http.Handler, target, id, fieldName string, checkpoint *form.FormConcrete, cookies []*http.Cookie, filename string) *httptest.ResponseRecorder {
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
	if id != "" {
		request.SetPathValue("id", id)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Upload-File-Name", fieldName)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// An upload field's FileRules (the developer's allowed types, sizes and
// counts) were stored and never read: any file was accepted. The upload
// route now refuses a file they reject before the driver stores it.
func TestUploadFieldEnforcesItsFileRules(t *testing.T) {
	for name, tc := range map[string]struct {
		filename string
		accepted bool
	}{
		"a file the rules allow":  {"report.pdf", true},
		"a file the rules refuse": {"tool.exe", false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			definition := form.New[ruledUploadModel](nil).
				ID("ruled-uploads").
				Operation("create").
				Schema(fields.NewFileUpload[ruledUploadModel]("Document", uploads).
					Path("documents").
					FileRules(rules.AllowedExtensions([]string{".pdf"})))
			resolvable := form.NewFormResolvable("ruled-uploads", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/ruled-uploads/form", nil))

			response := postUpload(t, mux, "/ruled-uploads/form/upload?feid=ruled-uploads", "", checkpoint, cookies, tc.filename)
			if tc.accepted {
				if response.Code != http.StatusOK || len(uploads.processed) != 1 {
					t.Fatalf("status %d, processed %v; want the upload accepted", response.Code, uploads.processed)
				}
				return
			}
			if response.Code != http.StatusBadRequest || len(uploads.processed) != 0 {
				t.Fatalf("status %d, processed %v; want the upload refused before it is stored", response.Code, uploads.processed)
			}
		})
	}
}

// refusingUploadDriver fails to store any upload, as a full disk does.
type refusingUploadDriver struct {
	*promotionFileDriver
	err error
}

func (d refusingUploadDriver) Process(context.Context, []*files.FileMetadata, string, string) (string, error) {
	return "", d.err
}

// An upload the storage failed to take was only logged: the app's
// ErrorReporter gets the driver's error, and the user is told no more than
// that the upload failed.
func TestAFailedUploadIsReported(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[ruledUploadModel]()
	viewdefaults.RegisterDefaultViews()
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

	full := errors.New("no space left on device")
	definition := form.New[ruledUploadModel](nil).
		ID("failed-uploads").
		Operation("create").
		Schema(fields.NewFileUpload[ruledUploadModel]("Document", refusingUploadDriver{newPromotionFileDriver(), full}).Path("documents"))
	resolvable := form.NewFormResolvable("failed-uploads", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/failed-uploads/form", nil))

	response := postUpload(t, mux, "/failed-uploads/form/upload?feid=failed-uploads", "", checkpoint, cookies, "report.pdf")
	if response.Code != http.StatusBadRequest || strings.Contains(response.Body.String(), full.Error()) {
		t.Errorf("the upload answered %d with %q, want 400 without the driver's error", response.Code, response.Body.String())
	}
	if len(reported) != 1 || !errors.Is(reported[0], full) {
		t.Errorf("reported %v, want the driver's error", reported)
	}
}

// Size, type and name limits used to run on every file in the storage and
// temporary directories as well as the new upload, so a file stored earlier
// (by another record or field sharing the directory, or before a rule was
// tightened) made the field refuse every upload. They now judge the new file
// only; count limits still count the field's files.
func TestUploadRulesJudgeTheNewFileOnly(t *testing.T) {
	type configure func(*fields.FileUploadResolvable[ruledUploadModel]) *fields.FileUploadResolvable[ruledUploadModel]
	pdfOnly := func(f *fields.FileUploadResolvable[ruledUploadModel]) *fields.FileUploadResolvable[ruledUploadModel] {
		return f.AllowedExtensions([]string{".pdf"})
	}
	pdfOnlyRule := func(f *fields.FileUploadResolvable[ruledUploadModel]) *fields.FileUploadResolvable[ruledUploadModel] {
		return f.FileRules(rules.AllowedExtensions([]string{".pdf"}))
	}
	for name, tc := range map[string]struct {
		configure configure
		stored    map[string]*files.FileReadData
		temp      map[string]*files.FileReadData
		document  string
		filename  string
		accepted  bool
	}{
		"type limit, another record's file in the directory": {
			configure: pdfOnly,
			stored:    map[string]*files.FileReadData{"other-1": {Name: "photo.png", Extension: ".png", MIME: "image/png"}},
			filename:  "report.pdf",
			accepted:  true,
		},
		"type limit, another draft's upload in the temporary directory": {
			configure: pdfOnly,
			temp:      map[string]*files.FileReadData{"draft-1": {Name: "photo.png", Extension: ".png", MIME: "image/png"}},
			filename:  "report.pdf",
			accepted:  true,
		},
		"size limit, a larger file already stored": {
			configure: func(f *fields.FileUploadResolvable[ruledUploadModel]) *fields.FileUploadResolvable[ruledUploadModel] {
				return f.MaxSizeBytes(1000)
			},
			stored:   map[string]*files.FileReadData{"other-1": {Name: "big.pdf", Extension: ".pdf", Size: 5000}},
			filename: "report.pdf",
			accepted: true,
		},
		"FileRules type rule, this record's older file": {
			configure: pdfOnlyRule,
			stored:    map[string]*files.FileReadData{"old-1": {Name: "old.docx", Extension: ".docx", MIME: "application/zip"}},
			document:  "old-1",
			filename:  "report.pdf",
			accepted:  true,
		},
		"type limit still refuses the new file": {
			configure: pdfOnly,
			stored:    map[string]*files.FileReadData{"old-1": {Name: "old.pdf", Extension: ".pdf"}},
			document:  "old-1",
			filename:  "tool.exe",
		},
		"FileRules type rule still refuses the new file": {
			configure: pdfOnlyRule,
			filename:  "tool.exe",
		},
		"FileRules count rule still counts the field's files": {
			configure: func(f *fields.FileUploadResolvable[ruledUploadModel]) *fields.FileUploadResolvable[ruledUploadModel] {
				return f.FileRules(rules.MaxFileCount(1))
			},
			stored:   map[string]*files.FileReadData{"old-1": {Name: "old.pdf", Extension: ".pdf"}},
			document: "old-1",
			filename: "report.pdf",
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
			for id, file := range tc.temp {
				uploads.temp[id] = file
			}
			rows := []ruledUploadModel{{ID: 1, Document: tc.document}}
			field := tc.configure(fields.NewFileUpload[ruledUploadModel]("Document", uploads).Path("documents").Multiple())
			definition := form.New[ruledUploadModel](slicedriver.New(&rows, nil)).
				ID("ruled").
				Operation("edit").
				Schema(field)
			resolvable := form.NewFormResolvable("ruled/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/ruled/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, tc.filename)
			if tc.accepted {
				if response.Code != http.StatusOK || len(uploads.processed) != 1 {
					t.Fatalf("%s: status %d %q, processed %v; want the upload accepted", tc.filename, response.Code, firstBodyLine(response.Body.String()), uploads.processed)
				}
				return
			}
			if response.Code != http.StatusBadRequest || len(uploads.processed) != 0 {
				t.Fatalf("%s: status %d, processed %v; want the upload refused before it is stored", tc.filename, response.Code, uploads.processed)
			}
		})
	}
}

// MaxFilenameLength was only passed to FilePond; the upload route never
// checked it, so any client could store a longer name.
func TestUploadFieldEnforcesItsFilenameLength(t *testing.T) {
	for name, tc := range map[string]struct {
		filename string
		accepted bool
	}{
		"a name within the limit": {"short.pdf", true},
		"a longer name":           {"a-much-longer-name.pdf", false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			definition := form.New[ruledUploadModel](nil).
				ID("named-uploads").
				Operation("create").
				Schema(fields.NewFileUpload[ruledUploadModel]("Document", uploads).
					Path("documents").
					MaxFilenameLength(12))
			resolvable := form.NewFormResolvable("named-uploads", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/named-uploads/form", nil))

			response := postUpload(t, mux, "/named-uploads/form/upload?feid=named-uploads", "", checkpoint, cookies, tc.filename)
			if accepted := response.Code == http.StatusOK && len(uploads.processed) == 1; accepted != tc.accepted {
				t.Fatalf("%s: status %d, processed %v; want accepted %v", tc.filename, response.Code, uploads.processed, tc.accepted)
			}
		})
	}
}

// A size limit of 0 refused every file, "File size exceeds maximum allowed (0
// bytes)", while the uploader showed no limit. It is off, as the other limits
// are at 0; a callback that fails still stores nothing.
func TestUploadFieldTakesASizeLimitOfZeroAsNone(t *testing.T) {
	type upload = *fields.FileUploadResolvable[ruledUploadModel]
	rendered := false
	for name, tc := range map[string]struct {
		limited  func(upload) upload
		accepted bool
	}{
		"MaxSizeBytes(0)": {func(f upload) upload { return f.MaxSizeBytes(0) }, true},
		"MaxSizeBytesFn returning 0": {func(f upload) upload {
			return f.MaxSizeBytesFn(func(*ctxform.Field[ruledUploadModel]) (int64, error) { return 0, nil })
		}, true},
		"MaxSizeBytesFn failing": {func(f upload) upload {
			return f.MaxSizeBytesFn(func(*ctxform.Field[ruledUploadModel]) (int64, error) {
				if rendered {
					return 0, errors.New("no limits today")
				}
				return 0, nil
			})
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			definition := form.New[ruledUploadModel](nil).ID("sized-uploads").Operation("create").
				Schema(tc.limited(fields.NewFileUpload[ruledUploadModel]("Document", uploads).Path("documents")))
			resolvable := form.NewFormResolvable("sized-uploads", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			rendered = false
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/sized-uploads/form", nil))
			rendered = true

			response := postUpload(t, mux, "/sized-uploads/form/upload?feid=sized-uploads", "", checkpoint, cookies, "report.pdf")
			if accepted := response.Code == http.StatusOK && len(uploads.processed) == 1; accepted != tc.accepted {
				t.Fatalf("status %d %q, processed %v; want accepted %v", response.Code, firstBodyLine(response.Body.String()), uploads.processed, tc.accepted)
			}
		})
	}
}

// A developer's FileRule can fail for a reason that is not the user's, such
// as a lookup that could not reach the database. The upload route answered
// with that error's text; only a rule's validation message is shown now.
func TestUploadRefusalShowsOnlyValidationMessages(t *testing.T) {
	for name, tc := range map[string]struct {
		refusal error
		want    string
	}{
		"a validation message": {
			refusal: rules.NewValidationError("Only one invoice per order"),
			want:    "Only one invoice per order",
		},
		"a wrapped validation message": {
			refusal: fmt.Errorf("invoice rule: %w", rules.NewValidationError("Only one invoice per order")),
			want:    "Only one invoice per order",
		},
		"an internal error": {
			refusal: errors.New("invoice lookup: dial tcp 10.0.0.5:5432: connection refused"),
			want:    "Bad request",
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ruledUploadModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := &recordingUploadDriver{promotionFileDriver: newPromotionFileDriver()}
			definition := form.New[ruledUploadModel](nil).
				ID("invoice-uploads").
				Operation("create").
				Schema(fields.NewFileUpload[ruledUploadModel]("Document", uploads).
					Path("documents").
					FileRules(&rules.FileRule{ValidationCallback: func(ctxrules.ICtxRule, []rules.FileRuleData) error {
						return tc.refusal
					}}))
			resolvable := form.NewFormResolvable("invoice-uploads", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/invoice-uploads/form", nil))

			response := postUpload(t, mux, "/invoice-uploads/form/upload?feid=invoice-uploads", "", checkpoint, cookies, "invoice.pdf")
			body := strings.TrimSpace(response.Body.String())
			if response.Code != http.StatusBadRequest || body != tc.want || len(uploads.processed) != 0 {
				t.Fatalf("status %d, body %q, processed %v; want 400 %q and nothing stored", response.Code, body, uploads.processed, tc.want)
			}
		})
	}
}
