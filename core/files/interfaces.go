package files

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

// FilePondDriver specifies the functions required to interface with filepond and allows users to customize
// their own handlers to drive their files from their desired sources (default is locally)
// For the sake of simplicity with Iridium V1, we've ignored a few additional file pond features (will come eventually)
// those being: Fetch, ProcessChunks, & Restore
// https://pqina.nl/filepond/docs/api/server/
type FilePondDriver[T core.Model] interface {
	// HandleServerRequest is the director for all subsequent methods. Filepond uses CRUD operations to differentiate what should happen. This is your entry point.
	//HandleServerRequest(formUploaderName string, ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) error

	// Process handles uploading a file asynchronously to a temporary directory and supplying a unique for the form to reference.
	// Although process expects a map of fileheaders, filepond actually does singluar request even if the user uploads multiple files at once.
	// Meaning we should only ever expect one file in thie multi-part file header map when processing. We run this once for each file upload individually, essentially.
	// Additionally, filepond recommends in their docs that the folder name be the uuid returned to the user: ./storage/tmp/{uuid}/{filename}
	Process(files []*FileMetadata) (string, error)

	// MoveProcessed is called after a form is submitted. It will move files in a tmp directory used by Process, into their final storage location
	MoveProcessed(fileUid string, targetedPath string) error

	// Revert will temporary files. When Process places them in a tmp directory, the user can ask to remove them before submitting their form
	Revert(fileUid string) error

	// Load will serve up a stored file back to the front-end so users can edit it.
	Load(ctx *context.FieldContext[T], fileUid string, targetedPath string) error

	// Remove will remove any files stored in permanent storage. For removing temp files, see Revert
	Remove(fileUid string, targetedPath string) error

	ListFiles(targetedPath string) (map[string]FileReadData, error)
}
