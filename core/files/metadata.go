package files

import (
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

// FileMetadata contains a FileHeader pointing to a file a user is attempting to upload and additional meta fields.
// Fields with a suffix of `UnSafe` are specified as so because they get their information from the file's request headers.
// Users are able to manipulate this meta-data and so it should never be used as an absolute form of file validation.
// I.E. ExtensionUnSafe is useful for well-meaning users to check file extensions, but you should not rely on honest users for your security profile.
// Prefer fields like SizeBytes and MimeType which are generated server side by Iridium after opening and inspecting each file.
type FileMetadata struct {
	// FilenameUnsafe contains the filename provided by the file header apart of the request.
	FilenameUnsafe string
	// SizeBytes is validated server size. Prefer this over FileHeader.Size
	SizeBytes int64
	// MimeType is validated server size using http.DetectContentType. Prefer this FileHeader.MimeType.
	MimeType string
	// ExtensionUnSafe is the extension apart of the file header's name
	ExtensionUnSafe string
	// FileHeader is the file header apart of the originating request.
	FileHeader *multipart.FileHeader
}

func (f *FileMetadata) GetExtension() string {
	return f.ExtensionUnSafe
}

func (f *FileMetadata) GetName() string {
	return f.FilenameUnsafe
}

func (f *FileMetadata) GetSize() int64 {
	return f.SizeBytes
}

func (f *FileMetadata) GetMimeType() string {
	return f.MimeType
}

// ExtractMetadata will open and inspect files before passing their information deeper into Iridium (like to our validation rules,
// and then our file drivers). While it's unfortunate we need to scan every file server-side because we are provided meta-data in the request,
// you really should never trust request metadata about files. Way too easy for an attacker to manipulate :/
func ExtractMetadata(files []*multipart.FileHeader) ([]*FileMetadata, error) {
	metaArr := make([]*FileMetadata, 0)

	for _, fh := range files {
		file, err := fh.Open()
		if err != nil {
			return nil, err
		}

		// Read first 512 bytes for content type detection
		buffer := make([]byte, 512)
		_, err = file.Read(buffer)
		if err != nil && err.Error() != "EOF" {
			return nil, err
		}
		err = file.Close()
		if err != nil {
			return nil, err
		}

		// Detect MIME type
		mimeType := http.DetectContentType(buffer)

		ext := strings.ToLower(filepath.Ext(fh.Filename))

		meta := &FileMetadata{
			FilenameUnsafe:  fh.Filename,
			SizeBytes:       fh.Size,
			MimeType:        mimeType,
			ExtensionUnSafe: ext,
			FileHeader:      fh,
		}

		metaArr = append(metaArr, meta)
	}
	return metaArr, nil
}
