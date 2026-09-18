package form

import (
	"errors"
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/files"
)

type fileReferenceTestDriver struct {
	storage     map[string]map[string]*files.FileReadData
	temp        map[string]map[string]*files.FileReadData
	tempByOwner map[string]map[string]map[string]*files.FileReadData
}

func (fileReferenceTestDriver) Process([]*files.FileMetadata, string) (string, error) {
	return "", errors.New("not implemented")
}

func (fileReferenceTestDriver) ProcessForOwner([]*files.FileMetadata, string, string) (string, error) {
	return "", errors.New("not implemented")
}

func (fileReferenceTestDriver) MoveProcessed(string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) MoveProcessedForOwner(string, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Revert(string, string) error { return errors.New("not implemented") }

func (fileReferenceTestDriver) RevertForOwner(string, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Load(http.ResponseWriter, *http.Request, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Delete(string, string) error { return errors.New("not implemented") }

func (fileReferenceTestDriver) FindFileByUUID(string, ...string) (string, string, error) {
	return "", "", errors.New("not implemented")
}

func (d fileReferenceTestDriver) ListStorageFiles(path string) (map[string]*files.FileReadData, error) {
	return d.storage[path], nil
}

func (d fileReferenceTestDriver) ListTempFiles(path string) (map[string]*files.FileReadData, error) {
	return d.temp[path], nil
}

func (d fileReferenceTestDriver) ListTempFilesForOwner(path, owner string) (map[string]*files.FileReadData, error) {
	if d.tempByOwner != nil {
		return d.tempByOwner[owner][path], nil
	}
	return d.temp[path], nil
}

func (fileReferenceTestDriver) CountStorageFiles(string) (int, error) { return 0, nil }

func (fileReferenceTestDriver) CountTmpFiles(string) (int, error) { return 0, nil }

func TestFileReferenceChecksUseTheCurrentUploaderStorageScope(t *testing.T) {
	stored := &files.FileReadData{}
	pending := &files.FileReadData{}
	driver := fileReferenceTestDriver{
		storage: map[string]map[string]*files.FileReadData{
			"documents": {"stored-id": stored},
		},
		temp: map[string]map[string]*files.FileReadData{
			"documents": {"pending-id": pending},
		},
	}
	uploader := &components.FileUploadConcrete{Driver: driver}

	if !fileReferenceInStorage(uploader, "stored-id", "documents") {
		t.Fatal("expected the stored reference to be accepted in its path")
	}
	if fileReferenceInStorage(uploader, "pending-id", "documents") {
		t.Fatal("temporary references must not be loadable from storage")
	}
	if !fileReferenceBelongsToField(uploader, "pending-id", "documents") {
		t.Fatal("expected a pending reference to be accepted for attachment or removal")
	}
	if fileReferenceBelongsToField(uploader, "stored-id", "other") {
		t.Fatal("a reference from another storage path must be rejected")
	}
}

func TestFileReferenceChecksRequireTheDraftOwner(t *testing.T) {
	pending := &files.FileReadData{}
	driver := fileReferenceTestDriver{
		tempByOwner: map[string]map[string]map[string]*files.FileReadData{
			"draft-a": {
				"documents": {"pending-id": pending},
			},
		},
	}
	uploader := &components.FileUploadConcrete{Driver: driver}

	if !fileReferenceBelongsToFieldForOwner(uploader, "pending-id", "documents", "draft-a") {
		t.Fatal("expected the draft owner to be allowed to reference its pending upload")
	}
	if fileReferenceBelongsToFieldForOwner(uploader, "pending-id", "documents", "draft-b") {
		t.Fatal("a pending upload must not be claimable by another draft owner")
	}
}

var _ files.FilePondDriver = fileReferenceTestDriver{}
