package files

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"
)

// FileMetadata contains a FileHeader pointing to a file a user is attempting to upload and additional meta fields.
// Fields with a suffix of `UnSafe` are specified as so because they get their information from the file's request headers.
// Users are able to manipulate this meta-data and so it should never be used as an absolute form of file validation.
// I.E. ExtensionUnSafe is useful for well-meaning users to check file extensions, but you should not rely on honest users for your security profile.
// Prefer fields like SizeBytes and MIMEType which are generated server side by Iridium after opening and inspecting each file.
type FileMetadata struct {
	// FilenameUnsafe contains the filename provided by the file header apart of the request.
	FilenameUnsafe string
	// SizeBytes is validated server size. Prefer this over FileHeader.Size
	SizeBytes int64
	// MIMEType is validated server size using http.DetectContentType. Prefer this FileHeader.MIMEType.
	MIMEType string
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

func (f *FileMetadata) GetMIMEType() string {
	return f.MIMEType
}

// cleanFileName replaces the characters of an uploaded file's name that can
// end a line or reorder how it reads with an underscore: control characters,
// line and paragraph separators, and bidirectional controls. The name comes
// from the request (an RFC 2231 filename* can carry a newline), and it ends
// up in the stored file's name and in log lines.
func cleanFileName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r), r == ' ', r == ' ',
			r >= '‪' && r <= '‮', r >= '⁦' && r <= '⁩':
			return '_'
		}
		return r
	}, name)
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

		// Sniff the first 512 bytes, or the whole file when it is shorter:
		// the buffer's zero padding would make any short text file binary.
		buffer := make([]byte, 512)
		n, err := io.ReadFull(file, buffer)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			_ = file.Close()
			return nil, err
		}
		err = file.Close()
		if err != nil {
			return nil, err
		}

		mimeType := http.DetectContentType(buffer[:n])

		name := cleanFileName(fh.Filename)
		ext := strings.ToLower(filepath.Ext(name))

		meta := &FileMetadata{
			FilenameUnsafe:  name,
			SizeBytes:       fh.Size,
			MIMEType:        mimeType,
			ExtensionUnSafe: ext,
			FileHeader:      fh,
		}

		metaArr = append(metaArr, meta)
	}
	return metaArr, nil
}
