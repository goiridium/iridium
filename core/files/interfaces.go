package files

import (
	"net/http"
)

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

	// MoveProcessed is called after a form is submitted. It will move files in a tmp directory used by Process, into their final storage location
	MoveProcessed(fileUid string, filePath string) error

	// Revert will temporary files. When Process places them in a tmp directory, the user can ask to remove them before submitting their form
	Revert(fileUid string, tmpDirectory string) error

	// Load will serve up a stored file back to the front-end so users can edit it.
	Load(w http.ResponseWriter, r *http.Request, fileUid string, targetedPath string) error

	// Remove will remove any files stored in permanent storage. For removing temp files, see Revert
	Remove(fileUid string, storageDirectory string) error

	FindFilePathByUUID(fileUid string, searchDir string) (fullPath string, fileName string, err error)

	ListStorageFiles(storageDirectory string) (map[string]*FileReadData, error)
	ListTempFiles(tmpDirectory string) (map[string]*FileReadData, error)
	CountStorageFiles(storagePath string) (int, error)
	CountTmpFiles(tmpDirectory string) (int, error)
}
