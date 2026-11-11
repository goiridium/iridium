package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// promotionFileDriver keeps files in memory: uploads start as temporary
// files and a submitted form promotes them into storage.
type promotionFileDriver struct {
	mu      sync.Mutex
	temp    map[string]*files.FileReadData
	storage map[string]*files.FileReadData
	deleted []string
}

func newPromotionFileDriver(tempIDs ...string) *promotionFileDriver {
	d := &promotionFileDriver{temp: map[string]*files.FileReadData{}, storage: map[string]*files.FileReadData{}}
	for _, id := range tempIDs {
		d.temp[id] = &files.FileReadData{}
	}
	return d
}

func (d *promotionFileDriver) Process([]*files.FileMetadata, string) (string, error) {
	return "", errors.New("not implemented")
}
func (d *promotionFileDriver) ProcessForOwner([]*files.FileMetadata, string, string) (string, error) {
	return "", errors.New("not implemented")
}
func (d *promotionFileDriver) MoveProcessed(string, string) error {
	return errors.New("not implemented")
}
func (d *promotionFileDriver) MoveProcessedForOwner(fileID, _, _ string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	file, ok := d.temp[fileID]
	if !ok {
		return errors.New("no such temporary file")
	}
	delete(d.temp, fileID)
	d.storage[fileID] = file
	return nil
}
func (d *promotionFileDriver) Revert(string, string) error                 { return nil }
func (d *promotionFileDriver) RevertForOwner(string, string, string) error { return nil }
func (d *promotionFileDriver) Load(http.ResponseWriter, *http.Request, string, string) error {
	return errors.New("not implemented")
}
func (d *promotionFileDriver) Delete(fileID, _ string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.storage, fileID)
	d.deleted = append(d.deleted, fileID)
	return nil
}
func (d *promotionFileDriver) FindFileByUUID(string, ...string) (string, string, error) {
	return "", "", errors.New("not implemented")
}
func (d *promotionFileDriver) ListStorageFiles(string) (map[string]*files.FileReadData, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	listed := make(map[string]*files.FileReadData, len(d.storage))
	for id, file := range d.storage {
		listed[id] = file
	}
	return listed, nil
}
func (d *promotionFileDriver) ListTempFiles(path string) (map[string]*files.FileReadData, error) {
	return d.ListTempFilesForOwner(path, "")
}
func (d *promotionFileDriver) ListTempFilesForOwner(string, string) (map[string]*files.FileReadData, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	listed := make(map[string]*files.FileReadData, len(d.temp))
	for id, file := range d.temp {
		listed[id] = file
	}
	return listed, nil
}
func (d *promotionFileDriver) CountStorageFiles(string) (int, error) { return len(d.storage), nil }
func (d *promotionFileDriver) CountTmpFiles(string) (int, error)     { return len(d.temp), nil }

var _ files.FilePondDriver = (*promotionFileDriver)(nil)

type attachmentModel struct {
	ID       uint
	Document string
}

// An action that stores the model itself (through its own service rather
// than ctx.Save) succeeded, and the upload it referenced was then deleted:
// promoted files were rolled back after every successful action that did not
// call ctx.Save or ctx.MarkStateClean.
func TestCustomActionKeepsPromotedUploads(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[attachmentModel]()
	viewdefaults.RegisterDefaultViews()

	uploads := newPromotionFileDriver("upload-1")
	var stored []attachmentModel
	definition := form.NewForm[attachmentModel](nil).
		FEID("attachment").
		Operation("create").
		Schema(components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents")).
		Action(func(ctx *ctxForm.FormSubmit[attachmentModel]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			stored = append(stored, *model)
			return nil
		})
	resolvable := form.NewFormResolvable("attachments", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments/form", nil))
	request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments/form/action?feid=attachment", checkpoint, cookies, "",
		url.Values{"Document": {"upload-1"}}, []string{"Document"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/attachments/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("submit: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if len(stored) != 1 || stored[0].Document != "upload-1" {
		t.Fatalf("expected the action to store the upload reference, got %+v", stored)
	}
	if _, ok := uploads.storage["upload-1"]; !ok {
		t.Fatalf("the stored record references a file that is gone (deleted: %v)", uploads.deleted)
	}
}

// An action that fails or halts removes the uploads its submission promoted:
// nothing references them.
func TestFailedActionRemovesItsPromotedUploads(t *testing.T) {
	for name, fail := range map[string]func(*ctxForm.FormSubmit[attachmentModel]) error{
		"error": func(*ctxForm.FormSubmit[attachmentModel]) error { return errors.New("payment failed") },
		"halt":  func(ctx *ctxForm.FormSubmit[attachmentModel]) error { return ctx.Halt("Payment failed") },
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[attachmentModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := newPromotionFileDriver("upload-1")
			definition := form.NewForm[attachmentModel](nil).
				FEID("attachment").
				Operation("create").
				Schema(components.NewFileUploadResolvable[attachmentModel]("Document", uploads).Path("documents")).
				Action(fail)
			resolvable := form.NewFormResolvable("attachments", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments/form", nil))
			request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments/form/action?feid=attachment", checkpoint, cookies, "",
				url.Values{"Document": {"upload-1"}}, []string{"Document"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/attachments/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code < 400 {
				t.Fatalf("a failed action answered %d", response.Code)
			}
			if _, kept := uploads.storage["upload-1"]; kept || len(uploads.deleted) != 1 {
				t.Fatalf("the failed action's upload stayed in storage (deleted: %v)", uploads.deleted)
			}
		})
	}
}

type lockedAttachmentModel struct {
	ID       uint
	Name     string
	Document string
}

type lockedUpload = components.FileUploadResolvable[lockedAttachmentModel, string]

// A record with an attachment could not be saved while its upload field was
// disabled, read-only or hidden (a contract shown read-only to most users):
// the stored reference loaded from the record was refused as if the user had
// submitted it, and every save answered 400.
func TestLockedUploadFieldDoesNotBlockSaving(t *testing.T) {
	for name, lock := range map[string]func(*lockedUpload) *lockedUpload{
		"disabled":  func(f *lockedUpload) *lockedUpload { return f.Disabled() },
		"read-only": func(f *lockedUpload) *lockedUpload { return f.ReadOnly() },
		"hidden":    func(f *lockedUpload) *lockedUpload { return f.Hidden() },
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lockedAttachmentModel]()
			viewdefaults.RegisterDefaultViews()

			uploads := newPromotionFileDriver()
			uploads.storage["stored-1"] = &files.FileReadData{}
			rows := []lockedAttachmentModel{{ID: 1, Name: "old", Document: "stored-1"}}
			definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("locked-upload").
				Operation("edit").
				Schema(
					components.NewInputResolvable[lockedAttachmentModel, string]("Name"),
					lock(components.NewFileUploadResolvable[lockedAttachmentModel]("Document", uploads).Path("documents")),
				)
			resolvable := form.NewFormResolvable("locked-upload/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			initial := httptest.NewRequest(http.MethodGet, "/locked-upload/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/locked-upload/1/form/action?feid=locked-upload", checkpoint, cookies, "",
				url.Values{"Name": {"new"}}, []string{"Name"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/locked-upload/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if rows[0].Name != "new" || rows[0].Document != "stored-1" {
				t.Fatalf("saved %+v, want the new name and the attachment kept", rows[0])
			}
			if _, ok := uploads.storage["stored-1"]; !ok {
				t.Fatal("the stored attachment was deleted")
			}
		})
	}
}

// A locked upload field keeps the record's own file: a request cannot put a
// new upload or another record's stored file into it.
func TestLockedUploadFieldRefusesForgedReferences(t *testing.T) {
	for lockName, lock := range map[string]func(*lockedUpload) *lockedUpload{
		"disabled":  func(f *lockedUpload) *lockedUpload { return f.Disabled() },
		"read-only": func(f *lockedUpload) *lockedUpload { return f.ReadOnly() },
		"hidden":    func(f *lockedUpload) *lockedUpload { return f.Hidden() },
	} {
		for forgedName, forged := range map[string]string{"new upload": "temp-1", "other record's file": "stored-2"} {
			t.Run(lockName+"/"+forgedName, func(t *testing.T) {
				configureStatefulForms(t)
				batch.RegisterUserType[lockedAttachmentModel]()
				viewdefaults.RegisterDefaultViews()

				uploads := newPromotionFileDriver("temp-1")
				uploads.storage["stored-1"] = &files.FileReadData{}
				uploads.storage["stored-2"] = &files.FileReadData{}
				rows := []lockedAttachmentModel{
					{ID: 1, Name: "old", Document: "stored-1"},
					{ID: 2, Name: "other", Document: "stored-2"},
				}
				definition := form.NewForm[lockedAttachmentModel](slicedriver.NewSliceDriver(&rows, nil)).
					FEID("locked-upload").
					Operation("edit").
					Schema(
						components.NewInputResolvable[lockedAttachmentModel, string]("Name"),
						lock(components.NewFileUploadResolvable[lockedAttachmentModel]("Document", uploads).Path("documents")),
					)
				resolvable := form.NewFormResolvable("locked-upload/{id}", definition)
				mux := http.NewServeMux()
				form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

				initial := httptest.NewRequest(http.MethodGet, "/locked-upload/1/form", nil)
				initial.SetPathValue("id", "1")
				checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
				request := statefulFormRequest[lockedAttachmentModel](t, http.MethodPost, "/locked-upload/1/form/action?feid=locked-upload", checkpoint, cookies, "",
					url.Values{"Name": {"new"}, "Document": {forged}}, []string{"Name", "Document"}, nil)
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-URL", "/locked-upload/1/edit")
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				if response.Code != http.StatusBadRequest || rows[0] != (lockedAttachmentModel{ID: 1, Name: "old", Document: "stored-1"}) {
					t.Fatalf("status %d, record %+v; want 400 and the record unchanged", response.Code, rows[0])
				}
				if _, promoted := uploads.storage["temp-1"]; promoted {
					t.Fatal("a forged upload was promoted into storage")
				}
			})
		}
	}
}

// racedMoveDriver is the local uploader with another submission of the same
// draft storing each upload just before this one moves it.
type racedMoveDriver struct {
	*files.LocalFileUploader
}

func (d racedMoveDriver) MoveProcessedForOwner(fileID, path, owner string) error {
	if err := d.LocalFileUploader.MoveProcessedForOwner(fileID, path, owner); err != nil {
		return err
	}
	return d.LocalFileUploader.MoveProcessedForOwner(fileID, path, owner)
}

// Two submissions of one draft both claimed its upload. The first stored it
// and saved; the second found it already stored, still counted it as its
// own, and when its action failed it deleted the file the first record
// references.
func TestFailedParallelSaveKeepsTheOtherSavesUpload(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[attachmentModel]()
	viewdefaults.RegisterDefaultViews()

	root := t.TempDir()
	driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
	definition := form.NewForm[attachmentModel](nil).
		FEID("attachment").
		Operation("create").
		Schema(components.NewFileUploadResolvable[attachmentModel]("Document", racedMoveDriver{driver}).Path("documents")).
		Action(func(ctx *ctxForm.FormSubmit[attachmentModel]) error {
			return ctx.Halt("This attachment is already saved")
		})
	resolvable := form.NewFormResolvable("attachments", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/attachments/form", nil))

	upload := postUpload(t, mux, "/attachments/form/upload?feid=attachment", "", checkpoint, cookies, "report.pdf")
	if upload.Code != http.StatusOK {
		t.Fatalf("upload: status %d, body %q", upload.Code, firstBodyLine(upload.Body.String()))
	}
	fileID := strings.TrimSpace(upload.Body.String())

	request := statefulFormRequest[attachmentModel](t, http.MethodPost, "/attachments/form/action?feid=attachment", checkpoint, cookies, "",
		url.Values{"Document": {fileID}}, []string{"Document"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/attachments/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	stored, err := driver.ListStorageFiles("documents")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stored[fileID]; !ok {
		t.Fatalf("the halted save deleted the upload another save stored (status %d)", response.Code)
	}
}
