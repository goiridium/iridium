package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// Each upload was checked against the storage directory's limit as the
// directory was then, so drafts that uploaded side by side each passed, and
// saving them all filled the directory past its limit. A save now checks the
// limit again with the files it promotes.
func TestSavingUploadsChecksTheStorageLimitAgain(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[ruledUploadModel]()
	viewdefaults.RegisterDefaultViews()

	root := t.TempDir()
	driver := files.NewLocalFileUploader(filepath.Join(root, "tmp"), filepath.Join(root, "storage"), false)
	rows := []ruledUploadModel{{ID: 1}, {ID: 2}}
	definition := form.NewForm[ruledUploadModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("ruled").
		Operation("edit").
		Schema(components.NewFileUploadResolvable[ruledUploadModel]("Document", driver).Path("documents").StorageMaxDirSize(20))
	resolvable := form.NewFormResolvable("ruled/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	// Two drafts, one per record, each upload a 16-byte file while the
	// directory is empty.
	type draft struct {
		id         string
		checkpoint *form.FormConcrete
		cookies    []*http.Cookie
		file       string
	}
	var drafts []draft
	for _, id := range []string{"1", "2"} {
		initial := httptest.NewRequest(http.MethodGet, "/ruled/"+id+"/form", nil)
		initial.SetPathValue("id", id)
		checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
		response := postUpload(t, mux, "/ruled/"+id+"/form/upload?feid=ruled", id, checkpoint, cookies, "report.pdf")
		if response.Code != http.StatusOK {
			t.Fatalf("record %s's upload: status %d %q", id, response.Code, firstBodyLine(response.Body.String()))
		}
		drafts = append(drafts, draft{id: id, checkpoint: checkpoint, cookies: cookies, file: strings.TrimSpace(response.Body.String())})
	}

	save := func(d draft) *httptest.ResponseRecorder {
		request := statefulFormRequest[ruledUploadModel](t, http.MethodPost, "/ruled/"+d.id+"/form/action?feid=ruled", d.checkpoint, d.cookies, d.id,
			url.Values{"Document": {d.file}}, []string{"Document"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/ruled/"+d.id+"/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	if response := save(drafts[0]); response.Code != http.StatusOK {
		t.Fatalf("the first save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
	}

	response := save(drafts[1])
	stored, err := driver.ListStorageFiles("documents")
	if err != nil {
		t.Fatal(err)
	}
	var size int64
	for _, file := range stored {
		size += file.Size
	}
	if response.Code == http.StatusOK || size > 20 {
		t.Fatalf("the second save: status %d, %d bytes stored; want it refused and the directory within its 20-byte limit", response.Code, size)
	}
	if rows[1].Document != "" {
		t.Fatalf("record 2 kept the refused upload: %q", rows[1].Document)
	}
}
