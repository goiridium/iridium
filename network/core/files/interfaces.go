package files

import "net/http"

// FilePondDriver specifies the functions required to interface with filepond and allows users to customize
// their own handlers to drive their files from their desired sources (default is locally)
// For the sake of simplicity with Iridium V1, we've ignored a few additional file pond features (will come eventually)
// those being: Fetch, ProcessChunks, & Restore
// https://pqina.nl/filepond/docs/api/server/
type FilePondDriver interface {
	// HandleServerRequest is the director for all subsequent methods. Filepond uses CRUD operations to differentiate what should happen. This is an entry point.
	HandleServerRequest(r *http.Request, w http.ResponseWriter)

	// Process handles uploading a file asynchronously to a temporary directory and supplying a unique for the form to reference.
	// Although process expects a map of fileheaders, filepond actually does singluar request even if the user uploads multiple files at once.
	// Meaning we should only ever expect one file in thie multi-part file header map when processing. We run this once for each file upload individually, essentially.
	// Additionally, filepond recommends in their docs that the folder name be the uuid returned to the user: ./storage/tmp/{uuid}/{filename}
	process()
	// MoveProcessed is called after a form is submitted. It will move files in a tmp directory used by Process, into their final storage location
	moveProcessed()
	// Revert will temporary files. When Process places them in a tmp directory, the user can ask to remove them before submitting their form
	revert()
	// Load will return a temporary file's info allowing the form to display which files are present. These files are not temp files, but legit files previously stored
	load()
	// Remove will remove any files stored in permanent storage. For removing temp files, see Revert
	remove()
}
