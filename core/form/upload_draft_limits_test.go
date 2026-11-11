package form_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync"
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

// Uploads go into the draft's own temporary directory, but the limits
// listed the path's shared temporary directory, which holds none of them:
// the temporary count and size limits, and the storage count limit, never
// counted what the form had already uploaded, so one draft could upload any
// number of files.
func TestUploadLimitsCountTheDraftsUploads(t *testing.T) {
	type configure func(*components.FileUploadResolvable[ruledUploadModel, []string]) *components.FileUploadResolvable[ruledUploadModel, []string]
	for name, tc := range map[string]struct {
		configure configure
		accepted  int
	}{
		"TempMaxFileCount(2)": {func(f *components.FileUploadResolvable[ruledUploadModel, []string]) *components.FileUploadResolvable[ruledUploadModel, []string] {
			return f.TempMaxFileCount(2)
		}, 2},
		"TempMaxDirSize(40), 16-byte files": {func(f *components.FileUploadResolvable[ruledUploadModel, []string]) *components.FileUploadResolvable[ruledUploadModel, []string] {
			return f.TempMaxDirSize(40)
		}, 2},
		// The pending uploads the value does not reference yet are bounded by
		// the temporary count StorageMaxFileCount implies (three times it);
		// the saved value is counted on save.
		"StorageMaxFileCount(1), temporary count 3": {func(f *components.FileUploadResolvable[ruledUploadModel, []string]) *components.FileUploadResolvable[ruledUploadModel, []string] {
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
			render := func() (*form.FormConcrete, []*http.Cookie) {
				initial := httptest.NewRequest(http.MethodGet, "/ruled/1/form", nil)
				initial.SetPathValue("id", "1")
				return renderStatefulFormRequest(t, resolvable, initial)
			}

			// Another draft's uploads do not count against this one.
			other, otherCookies := render()
			for i := 0; i < tc.accepted; i++ {
				if response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", other, otherCookies, fmt.Sprintf("other-%d.pdf", i)); response.Code != http.StatusOK {
					t.Fatalf("another draft's upload %d: status %d", i, response.Code)
				}
			}

			checkpoint, cookies := render()
			var codes []int
			for i := 0; i < tc.accepted+2; i++ {
				response := postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, fmt.Sprintf("report-%d.pdf", i))
				codes = append(codes, response.Code)
			}
			for i, code := range codes {
				want := http.StatusOK
				if i >= tc.accepted {
					want = http.StatusBadRequest
				}
				if code != want {
					t.Fatalf("statuses %v; want the first %d uploads accepted and the rest refused", codes, tc.accepted)
				}
			}
		})
	}
}

// Each upload checked the draft's limits and then stored its file, so uploads
// sent together all passed the check before any was stored: FilePond sends
// files in parallel, and a draft took more than its temporary limit.
func TestParallelUploadsStayWithinTheDraftsLimit(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[ruledUploadModel]()
	viewdefaults.RegisterDefaultViews()

	root := t.TempDir()
	driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
	rows := []ruledUploadModel{{ID: 1}}
	definition := form.NewForm[ruledUploadModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("ruled").
		Operation("edit").
		Schema(components.NewFileUploadResolvable[ruledUploadModel]("Document", driver).Path("documents").Multiple().TempMaxFileCount(2))
	resolvable := form.NewFormResolvable("ruled/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/ruled/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	const sent = 12
	codes := make([]int, sent)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range sent {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes[i] = postUpload(t, mux, "/ruled/1/form/upload?feid=ruled", "1", checkpoint, cookies, fmt.Sprintf("report-%d.pdf", i)).Code
		}()
	}
	close(start)
	wg.Wait()

	accepted := 0
	for _, code := range codes {
		if code == http.StatusOK {
			accepted++
		}
	}
	if accepted != 2 {
		t.Fatalf("%d of %d parallel uploads accepted (statuses %v), want 2", accepted, sent, codes)
	}
}

type identityDocumentsModel struct {
	ID    uint
	Front string
	Back  string
}

// Fields with the same Path share the draft's temporary directory, so the
// storage count limit must count only the files a field's value references,
// not the other field's pending upload.
func TestUploadFieldsSharingAPathCountTheirOwnFiles(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[identityDocumentsModel]()
	viewdefaults.RegisterDefaultViews()

	root := t.TempDir()
	driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
	var rows []identityDocumentsModel
	definition := form.NewForm[identityDocumentsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("identity").
		Operation("create").
		Schema(
			components.NewFileUploadResolvable[identityDocumentsModel]("Front", driver).Path("identity").StorageMaxFileCount(1),
			components.NewFileUploadResolvable[identityDocumentsModel]("Back", driver).Path("identity").StorageMaxFileCount(1),
		)
	resolvable := form.NewFormResolvable("identity", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/identity/form", nil))

	front := postUploadFor(t, mux, "/identity/form/upload?feid=identity", "", "Front", checkpoint, cookies, "front.pdf")
	back := postUploadFor(t, mux, "/identity/form/upload?feid=identity", "", "Back", checkpoint, cookies, "back.pdf")
	if front.Code != http.StatusOK || back.Code != http.StatusOK {
		t.Fatalf("one file per field: Front status %d, Back status %d %q; want both accepted", front.Code, back.Code, firstBodyLine(back.Body.String()))
	}
}

// The storage count limit is also checked when the form is saved, since the
// submitted value can reference more files than the limit.
func TestUploadStorageCountIsCheckedOnSave(t *testing.T) {
	for name, tc := range map[string]struct {
		posted   []string
		accepted bool
	}{
		"within the limit": {posted: []string{"upload-1", "upload-2"}, accepted: true},
		"over the limit":   {posted: []string{"upload-1", "upload-2", "upload-3"}, accepted: false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[attachmentModel]()
			viewdefaults.RegisterDefaultViews()
			uploads := newPromotionFileDriver("upload-1", "upload-2", "upload-3")
			ran := false
			definition := form.NewForm[attachmentModel](nil).
				FEID("attachment").
				Operation("create").
				Schema(components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents").Multiple().StorageMaxFileCount(2)).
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

			if tc.accepted != (response.Code == http.StatusOK && ran) {
				t.Fatalf("posted %d files: status %d, action ran %v; want accepted %v", len(tc.posted), response.Code, ran, tc.accepted)
			}
			if !tc.accepted && response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("posted %d files: status %d; want a validation failure", len(tc.posted), response.Code)
			}
		})
	}
}
