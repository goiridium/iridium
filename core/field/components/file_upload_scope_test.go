package components

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/nested"
	"github.com/iridiumgo/iridium/core/files"
)

// sharedStorageDriver stores every record's uploads in one directory, as the
// local driver does. Only the listing methods are exercised here.
type sharedStorageDriver struct {
	files.FilePondDriver
	stored map[string]*files.FileReadData
}

func (d sharedStorageDriver) ListStorageFiles(string) (map[string]*files.FileReadData, error) {
	return d.stored, nil
}

func (d sharedStorageDriver) ListTempFiles(string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{}, nil
}

func (d sharedStorageDriver) ListTempFilesForOwner(string, string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{}, nil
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
		FileUploadConfigConcrete: &nested.FileUploadConfigConcrete{MaxStorageFileCountInt: 1},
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
