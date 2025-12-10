package files

import (
	"mime/multipart"
	"os"
)

type FileMetadata struct {
	FullName  string
	SizeBytes int64
	MimeType  string
	Extension string
	*multipart.FileHeader
}

// ExtractMetadata will open and inspect files before passing their information deeper into Iridium (like to our validation rules,
// and then our file drivers). While it's unfortunate we need to scan every file server-side because we are provided meta-data in the request,
// you really should never trust request metadata about files. Way too easy for an attacker to manipulate :/
func ExtractMetadata(files map[string][]*multipart.FileHeader) (map[string]*FileMetadata, error) {

}
