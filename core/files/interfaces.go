package files

import (
	"errors"
	"net/http"
)

// ErrAlreadyStored is returned by a driver's MoveProcessed and
// MoveProcessedForOwner when the file is already in storage: this call did
// not move it.
var ErrAlreadyStored = errors.New("file is already in storage")

// FilePondDriver specifies the functions required to interface with filepond and allows users to customize
// their own handlers to drive their files from their desired sources (default is locally)
// For the sake of simplicity with Iridium V1, we've ignored a few additional file pond features (will come eventually)
// those being: Fetch, ProcessChunks, & Restore
// https://pqina.nl/filepond/docs/api/server/
type FilePondDriver interface {
	// Process handles uploading a file asynchronously to a temporary directory and supplying a unique for the form to reference.
	// Although process expects a map of fileheaders, filepond actually does singluar request even if the user uploads multiple files at once.
	// Meaning we should only ever expect one file in thie multi-part file header map when processing. We run this once for each file upload individually, essentially.
	// Additionally, filepond recommends in their docs that the folder name be the uuid returned to the user: ./storage/tmp/{uuid}/{filename}
	Process(files []*FileMetadata, tmpDirectory string) (string, error)
	// ProcessForOwner stores a temporary file in a draft-owned namespace. The
	// owner is the authenticated form draft ID, not a browser-supplied path.
	ProcessForOwner(files []*FileMetadata, tmpDirectory, owner string) (string, error)

	// MoveProcessed is called after a form is submitted. It will move files in a tmp directory used by Process, into their final storage location
	// It returns ErrAlreadyStored when the file is already in storage.
	MoveProcessed(fileUID string, filePath string) error
	// MoveProcessedForOwner promotes a draft-owned temporary file into the
	// normal storage path after the form action has been validated. It
	// returns ErrAlreadyStored when the file is already in storage (another
	// submission of the draft stored it), so a failed save does not delete
	// a file it did not store.
	MoveProcessedForOwner(fileUID, filePath, owner string) error

	// Revert will temporary files. When Process places them in a tmp directory, the user can ask to remove them before submitting their form
	Revert(fileUID string, tmpDirectory string) error
	// RevertForOwner removes a temporary file from its draft-owned namespace.
	RevertForOwner(fileUID, tmpDirectory, owner string) error

	// Load will serve up a stored file back to the front-end so users can edit it.
	Load(w http.ResponseWriter, r *http.Request, fileUID string, targetedPath string) error

	// Delete removes any files stored in permanent storage. For removing temp files, see Revert
	Delete(fileUID string, storageDirectory string) error

	FindFileByUUID(fileUID string, searchDir ...string) (fullPath string, fileName string, err error)

	ListStorageFiles(storageDirectory string) (map[string]*FileReadData, error)
	ListTempFiles(tmpDirectory string) (map[string]*FileReadData, error)
	// ListTempFilesForOwner lists only temporary files owned by one draft.
	ListTempFilesForOwner(tmpDirectory, owner string) (map[string]*FileReadData, error)
	CountStorageFiles(storagePath string) (int, error)
	CountTmpFiles(tmpDirectory string) (int, error)
}
