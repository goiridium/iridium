package files

import (
	"context"
	"errors"
	"net/http"
)

// ErrAlreadyStored is returned by a driver's MoveProcessed when the file is
// already in storage: this call did not move it.
var ErrAlreadyStored = errors.New("file is already in storage")

// FilePondDriver stores a file upload field's files: where uploads wait while
// their form is open, and where they go once it saves. LocalFileUploader keeps
// them on disk; an app writes its own driver to keep them elsewhere, such as
// in object storage.
//
// Every method that doesn't serve the file itself takes the context of the
// request it runs for (or of the job, for one that runs outside a request),
// so a driver can reach storage through it and stop when the request ends.
//
// Uploads wait in a namespace of their own for each form draft (owner, the
// draft's ID, which Iridium makes and checks), under the field's temporary
// directory, so one browser's uploads are never visible to another's form.
type FilePondDriver interface {
	// Process stores one upload (files has exactly one entry: FilePond sends
	// each file in a request of its own) in owner's namespace under
	// tmpDirectory, and returns the ID the form refers to it by.
	Process(ctx context.Context, files []*FileMetadata, tmpDirectory, owner string) (string, error)
	// MoveProcessed moves the upload fileUID from owner's namespace under
	// storageDirectory's temporary directory into storageDirectory, once the
	// form's action has been validated. It returns ErrAlreadyStored when the
	// file is already in storage (another submission of the draft stored
	// it), so a failed save doesn't delete a file it didn't store.
	MoveProcessed(ctx context.Context, fileUID, storageDirectory, owner string) error
	// Revert deletes the upload fileUID from owner's namespace under
	// tmpDirectory: the user removed it before saving the form.
	Revert(ctx context.Context, fileUID, tmpDirectory, owner string) error

	// Load serves the stored file fileUID from storageDirectory, so the user
	// can see or download it.
	Load(w http.ResponseWriter, r *http.Request, fileUID, storageDirectory string) error
	// Delete removes the stored file fileUID from storageDirectory.
	Delete(ctx context.Context, fileUID, storageDirectory string) error

	// StatStorageFile looks up the stored file fileUID in storageDirectory
	// without listing the directory. A file that isn't there is (nil, nil).
	StatStorageFile(ctx context.Context, fileUID, storageDirectory string) (*FileReadData, error)
	// ListStorageFiles lists every stored file in storageDirectory, keyed by
	// ID. Iridium lists a directory only to enforce a field's limit on the
	// directory's total size; it looks files up one at a time otherwise.
	ListStorageFiles(ctx context.Context, storageDirectory string) (map[string]*FileReadData, error)
	// ListTempFiles lists owner's uploads under tmpDirectory, keyed by ID.
	ListTempFiles(ctx context.Context, tmpDirectory, owner string) (map[string]*FileReadData, error)
}

// StoredFiles returns the stored files among ids, looked up one at a time,
// keyed by ID. An ID with no stored file is left out.
func StoredFiles(ctx context.Context, d FilePondDriver, storageDirectory string, ids ...string) (map[string]*FileReadData, error) {
	found := make(map[string]*FileReadData, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, seen := found[id]; seen {
			continue
		}
		data, err := d.StatStorageFile(ctx, id, storageDirectory)
		if err != nil {
			return nil, err
		}
		if data != nil {
			found[id] = data
		}
	}
	return found, nil
}
