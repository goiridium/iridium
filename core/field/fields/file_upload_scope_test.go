package fields

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields/nested"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/apptest"
)

// sharedStorageDriver stores every record's uploads in one directory, as the
// local driver does. Only the lookups are exercised here.
type sharedStorageDriver struct {
	files.FilePondDriver
	stored map[string]*files.FileReadData
	// temp holds the draft's pending uploads.
	temp map[string]*files.FileReadData
}

func (d sharedStorageDriver) StatStorageFile(_ context.Context, fileID, _ string) (*files.FileReadData, error) {
	return d.stored[fileID], nil
}

func (d sharedStorageDriver) ListStorageFiles(context.Context, string) (map[string]*files.FileReadData, error) {
	return d.stored, nil
}

func (d sharedStorageDriver) ListTempFiles(context.Context, string, string) (map[string]*files.FileReadData, error) {
	if d.temp == nil {
		return map[string]*files.FileReadData{}, nil
	}
	return d.temp, nil
}

func TestReferencedFilesOnlyReturnsTheFieldsOwnFiles(t *testing.T) {
	stored := map[string]*files.FileReadData{
		"mine":   {Name: "mine.png"},
		"theirs": {Name: "theirs.png"},
	}

	if got := referencedFiles(stored, nil); len(got) != 0 {
		t.Fatalf("a new record must not see stored uploads, got %v", got)
	}
	got := referencedFiles(stored, []string{"mine", "missing"})
	if len(got) != 1 || got["mine"] == nil {
		t.Fatalf("expected only the referenced file, got %v", got)
	}
}

func TestStorageFileCountIsScopedToTheFieldValue(t *testing.T) {
	uploader := &FileUploadConcrete{
		BaseFormFieldConcrete:    &field.BaseFormFieldConcrete{BaseFieldConcrete: &field.BaseFieldConcrete{ValueArr: []string{"mine"}}},
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{MultipleBool: true, MaxStorageFileCountInt: 1},
		Driver: sharedStorageDriver{stored: map[string]*files.FileReadData{
			"mine":   {Name: "mine.png"},
			"theirs": {Name: "theirs.png"},
		}},
	}

	// Another record's stored file must not count against this field's limit.
	if ok, err := uploader.Validate(nil, nil, "draft"); !ok || err != nil {
		t.Fatalf("expected the field's single file to pass a limit of 1, got ok=%v err=%v", ok, err)
	}
	// A second file on this field does exceed it.
	if ok, _ := uploader.Validate(nil, []*files.FileMetadata{{}}, "draft"); ok {
		t.Fatal("expected a second file on the same field to exceed the limit")
	}
}

// A single-file field's new upload was refused while the field held a stored
// file ("Maximum file count exceeded (1)"): the stored file counted until a
// save. The upload replaces it now. The draft's temporary limit still bounds
// the uploads, and a multi-file field still counts the files it holds.
func TestASingleFileFieldsUploadReplacesItsFileInTheCount(t *testing.T) {
	uploader := func(multiple bool, pending map[string]*files.FileReadData) *FileUploadConcrete {
		return &FileUploadConcrete{
			BaseFormFieldConcrete: &field.BaseFormFieldConcrete{BaseFieldConcrete: &field.BaseFieldConcrete{ValueArr: []string{"mine"}}},
			FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{
				MultipleBool:           multiple,
				MaxStorageFileCountInt: 1,
				MaxTempFileCountInt:    3,
			},
			Driver: sharedStorageDriver{stored: map[string]*files.FileReadData{"mine": {Name: "mine.png"}}, temp: pending},
		}
	}
	upload := []*files.FileMetadata{{}}

	if ok, err := uploader(false, nil).Validate(nil, upload, "draft"); !ok || err != nil {
		t.Fatalf("a single-file field's replacement: ok=%v err=%v; want it accepted", ok, err)
	}
	full := map[string]*files.FileReadData{"pending-1": {}, "pending-2": {}, "pending-3": {}}
	if ok, _ := uploader(false, full).Validate(nil, upload, "draft"); ok {
		t.Fatal("a fourth pending upload was accepted past the draft's temporary limit of 3")
	}
	if ok, _ := uploader(true, nil).Validate(nil, upload, "draft"); ok {
		t.Fatal("a multi-file field holding its limit accepted another file")
	}
}

// A text file named as a picture was told "File MIME type text/plain;
// charset=utf-8 is not allowed". The browser tells a file it refuses which
// types the field takes, by the app's names for them if it has any.
func TestARefusedFileIsToldTheTypesTheFieldTakes(t *testing.T) {
	notes := []rules.FileRuleData{&files.FileMetadata{FilenameUnsafe: "notes.png", ExtensionUnSafe: ".png", MIMEType: "text/plain; charset=utf-8"}}
	for want, labels := range map[string][]string{".jpg, .png": nil, "Photos": {"Photos"}} {
		upload := &FileUploadConcrete{FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{
			AllowedMIMETypesArr: []string{"image/jpeg", "image/png"},
			AcceptLabelsArr:     labels,
		}}
		want = "The file's content isn't of the expected type: " + want
		if err := upload.ValidateSave(nil, notes, nil); err == nil || err.Error() != want {
			t.Errorf("a file refused by a field that names its types %q is told %q, want %q", labels, err, want)
		}
	}
}

// The default uploader copied the storage paths from config.Config when the
// field was built, which in a normal main.go is before NewApp sets the
// app's config: the field kept ./storage/tmp and ./storage/files whatever the
// app configured. The paths are read when the field is used.
func TestDefaultUploaderUsesTheStoragePathsConfiguredLater(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })

	upload := NewFileUpload[uploadPathsModel]("Document")
	cfg := config.New()
	cfg.RootFileTempStoragePath = "/srv/app/uploads/tmp"
	cfg.RootFileStoragePath = "/srv/app/uploads/files"
	apptest.SetConfig(cfg)

	local, ok := upload.GetFilePondDriver(nil).(*files.LocalFileUploader)
	if !ok {
		t.Fatalf("the default driver is %T, want the local uploader", upload.GetFilePondDriver(nil))
	}
	if local.TempStoragePathStr != cfg.RootFileTempStoragePath || local.StoragePathStr != cfg.RootFileStoragePath {
		t.Fatalf("the uploader stores in %q and %q, want the configured paths", local.TempStoragePathStr, local.StoragePathStr)
	}
}

type uploadPathsModel struct{ Document string }

// A copied field, as each request resolves, keeps its parallel upload count.
func TestMaxParallelUploadsSurvivesACopy(t *testing.T) {
	static := NewFileUpload[uploadPathsModel]("Document").MaxParallelUploads(6)
	dynamic := NewFileUpload[uploadPathsModel]("Document").
		MaxParallelUploadsFn(func(*ctxform.Field[uploadPathsModel]) (int, error) { return 4, nil })
	ctx := &ctxform.Field[uploadPathsModel]{}
	for want, upload := range map[int]*FileUploadResolvable[uploadPathsModel]{6: static, 4: dynamic} {
		copied := upload.Copy().(*FileUploadResolvable[uploadPathsModel])
		if got := copied.MaxParallelUploadsInt.Get(ctx); got != want {
			t.Errorf("copied field uploads %d at once, want %d", got, want)
		}
	}
}
