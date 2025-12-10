package files

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
)

type FileUploadConfig interface {
	IsMultiple() bool
	GetMaxFilenameLength() uint
	GetMaxFileSizeBytes() int64
	GetMaxFileCount() uint
	GetMinFileCount() uint
	GetAllowedMimeTypes() []string
	GetBlockedExtensions() []string
	GetAllowedExtensions() []string
}

func ValidateFiles(config FileUploadConfig, files map[string][]*multipart.FileHeader) error {
	for _, fileHeaders := range files {
		for _, fh := range fileHeaders {
			// Check path traversal
			if strings.Contains(fh.Filename, "..") || strings.Contains(fh.Filename, "/") || strings.Contains(fh.Filename, "\\") {
				return fmt.Errorf("invalid filename: path traversal detected")
			}

			// Check file size
			if config.MaxFileSizeBytesInt > 0 {
				if fh.Size > i.MaxFileSizeBytesInt.StaticValue {
					return fmt.Errorf("file too large: %d bytes (max: %d)", fh.Size, i.MaxFileSizeBytesInt.StaticValue)
				}
			}

			if fh.Size == 0 {
				return fmt.Errorf("file is empty")
			}

			// Check MIME type
			if i.AllowedMimeTypesArr.IsStatic && len(i.AllowedMimeTypesArr.StaticValue) > 0 {
				mimeType := fh.Header.Get("Content-Type")
				allowed := false
				for _, allowedType := range i.AllowedMimeTypesArr.StaticValue {
					if mimeType == allowedType || strings.HasPrefix(mimeType, allowedType) {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("file type not allowed: %s", mimeType)
				}
			}

			// Check extensions
			ext := strings.ToLower(filepath.Ext(fh.Filename))

			// Blocked extensions
			if i.BlockedExtensionsArr.IsStatic && len(i.BlockedExtensionsArr.StaticValue) > 0 {
				for _, blocked := range i.BlockedExtensionsArr.StaticValue {
					if ext == strings.ToLower(blocked) {
						return fmt.Errorf("file extension not allowed: %s", ext)
					}
				}
			}

			// Allowed extensions
			if i.AllowedExtensionsArr.IsStatic && len(i.AllowedExtensionsArr.StaticValue) > 0 {
				allowed := false
				for _, allowedExt := range i.AllowedExtensionsArr.StaticValue {
					if ext == strings.ToLower(allowedExt) {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("file extension not allowed: %s", ext)
				}
			}
		}
	}
	return nil
}
