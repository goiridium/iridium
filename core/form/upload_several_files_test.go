package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type galleryModel struct {
	ID     uint
	Name   string
	Photos []string
}

type galleryUpload = fields.FileUploadResolvable[galleryModel]

// galleryRequest renders an edit form whose record holds two photos, and
// sends what the browser then sends: the new name and both photos, or those
// given. trigger names the live field, or is empty for a save.
func galleryRequest(t *testing.T, photos func(*galleryUpload) field.IFormFieldResolvable[galleryModel], name, trigger string, sent ...string) (*httptest.ResponseRecorder, *galleryModel) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[galleryModel]()
	viewdefaults.RegisterDefaultViews()

	uploads := newPromotionFileDriver()
	uploads.storage["photo-1"] = &files.FileReadData{}
	uploads.storage["photo-2"] = &files.FileReadData{}
	rows := []galleryModel{{ID: 1, Name: "old", Photos: []string{"photo-1", "photo-2"}}}
	resolvable := form.NewFormResolvable("gallery/{id}", form.New[galleryModel](slicedriver.New(&rows, nil)).
		ID("gallery").
		Operation("edit").
		Schema(
			fields.NewInput[galleryModel]("Name").Live(),
			photos(fields.NewFileUpload[galleryModel]("Photos", uploads).Path("photos").Multiple()),
		))
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/gallery/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	if sent == nil {
		sent = []string{"photo-1", "photo-2"}
	}
	path := "/gallery/1/form/action?feid=gallery"
	if trigger != "" {
		path = "/gallery/1/form/live?feid=gallery"
	}
	request := statefulFormRequest[galleryModel](t, http.MethodPost, path, checkpoint, cookies, "",
		url.Values{"Name": {name}, "Photos": sent}, nil, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/gallery/1/edit")
	if trigger != "" {
		request.Header.Set("X-Iridium-Field", trigger)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response, &rows[0]
}

// The form remembered only the first file of a field holding several, so the
// files the browser sends back unchanged counted as a change. A locked field
// refuses one: a form whose upload field was read-only or disabled answered
// 400 to every edit and every save once the record held two files.
func TestALockedUploadFieldWithSeveralFilesDoesNotBlockTheForm(t *testing.T) {
	for name, lock := range map[string]func(*galleryUpload) field.IFormFieldResolvable[galleryModel]{
		"read-only": func(f *galleryUpload) field.IFormFieldResolvable[galleryModel] { return f.ReadOnly() },
		"disabled":  func(f *galleryUpload) field.IFormFieldResolvable[galleryModel] { return f.Disabled() },
	} {
		t.Run(name, func(t *testing.T) {
			if response, _ := galleryRequest(t, lock, "new", "Name"); response.Code != http.StatusOK {
				t.Fatalf("live edit: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			response, saved := galleryRequest(t, lock, "new", "")
			if response.Code != http.StatusOK {
				t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if want := (galleryModel{ID: 1, Name: "new", Photos: []string{"photo-1", "photo-2"}}); !reflect.DeepEqual(*saved, want) {
				t.Fatalf("saved %+v, want %+v", *saved, want)
			}
		})
	}
}

// For the same reason the field's AfterStateUpdated ran on every live edit of
// another field, and a live request naming a field whose value had already
// been sent was refused: "This form can no longer be continued."
func TestUntouchedFilesAreNoChange(t *testing.T) {
	ran := 0
	hooked := func(f *galleryUpload) field.IFormFieldResolvable[galleryModel] {
		return f.Live().AfterStateUpdatedAs(func(state []string, _ *ctxform.Field[galleryModel]) ([]string, error) {
			ran++
			return state, nil
		})
	}
	for _, name := range []string{"new", "old"} {
		response, _ := galleryRequest(t, hooked, name, "Name")
		if ran != 0 {
			t.Errorf("live edit to %q: the photos' AfterStateUpdated ran, though nobody changed them", name)
		}
		if response.Code != http.StatusOK {
			t.Errorf("live edit to %q: status %d, body %q", name, response.Code, firstBodyLine(response.Body.String()))
		}
		ran = 0
	}
}

// The uploader sends one empty value when the user removes the last file. The
// record kept it: a list of one file that has no ID.
func TestRemovingEveryFileLeavesAnEmptyList(t *testing.T) {
	plain := func(f *galleryUpload) field.IFormFieldResolvable[galleryModel] { return f }
	response, saved := galleryRequest(t, plain, "new", "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if saved.Name != "new" || len(saved.Photos) != 0 {
		t.Fatalf("saved %q with photos %q, want none", saved.Name, saved.Photos)
	}
}
