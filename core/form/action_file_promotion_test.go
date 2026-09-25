package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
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
