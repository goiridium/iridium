package form

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/files"
)

type fileReferenceTestDriver struct {
	storage     map[string]map[string]*files.FileReadData
	tempByOwner map[string]map[string]map[string]*files.FileReadData
}

func (fileReferenceTestDriver) Process(context.Context, []*files.FileMetadata, string, string) (string, error) {
	return "", errors.New("not implemented")
}

func (fileReferenceTestDriver) MoveProcessed(context.Context, string, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Revert(context.Context, string, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Load(http.ResponseWriter, *http.Request, string, string) error {
	return errors.New("not implemented")
}

func (fileReferenceTestDriver) Delete(context.Context, string, string) error {
	return errors.New("not implemented")
}

func (d fileReferenceTestDriver) StatStorageFile(_ context.Context, fileID, path string) (*files.FileReadData, error) {
	return d.storage[path][fileID], nil
}

func (d fileReferenceTestDriver) ListStorageFiles(_ context.Context, path string) (map[string]*files.FileReadData, error) {
	return d.storage[path], nil
}

func (d fileReferenceTestDriver) ListTempFiles(_ context.Context, path, owner string) (map[string]*files.FileReadData, error) {
	return d.tempByOwner[owner][path], nil
}

func TestFileReferenceChecksUseTheCurrentUploaderStorageScope(t *testing.T) {
	stored := &files.FileReadData{}
	pending := &files.FileReadData{}
	driver := fileReferenceTestDriver{
		storage: map[string]map[string]*files.FileReadData{
			"documents": {"stored-id": stored},
		},
		tempByOwner: map[string]map[string]map[string]*files.FileReadData{
			"draft-a": {"documents": {"pending-id": pending}},
		},
	}
	uploader := &fields.FileUploadConcrete{Driver: driver}
	ctx := context.Background()

	if !fileReferenceInStorage(ctx, uploader, "stored-id", "documents") {
		t.Fatal("expected the stored reference to be accepted in its path")
	}
	if fileReferenceInStorage(ctx, uploader, "pending-id", "documents") {
		t.Fatal("temporary references must not be loadable from storage")
	}
	if !fileReferenceBelongsToField(ctx, uploader, "pending-id", "documents", "draft-a") {
		t.Fatal("expected a pending reference to be accepted for attachment or removal")
	}
	if fileReferenceBelongsToField(ctx, uploader, "stored-id", "other", "draft-a") {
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
	uploader := &fields.FileUploadConcrete{Driver: driver}
	ctx := context.Background()

	if !fileReferenceBelongsToField(ctx, uploader, "pending-id", "documents", "draft-a") {
		t.Fatal("expected the draft owner to be allowed to reference its pending upload")
	}
	if fileReferenceBelongsToField(ctx, uploader, "pending-id", "documents", "draft-b") {
		t.Fatal("a pending upload must not be claimable by another draft owner")
	}
}

var _ files.FilePondDriver = fileReferenceTestDriver{}
