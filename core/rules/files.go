package rules

import (
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type FileValidationCallback[T core.Model] = func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string)

var PathTraversalRejections = []string{"..", "/", "\\"}

func RejectFilePaths[T core.Model]() FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				for _, path := range PathTraversalRejections {
					if strings.Contains(fh.Filename, path) {
						return false, "invalid filename"
					}
				}
			}
		}
		return true, ""
	}
}

func MaxFileSize[T core.Model](max uint64) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				if uint64(fh.Size) > max {
					return false, "File size must not exceed " + strconv.FormatUint(max, 10) + " bytes"
				}
			}
		}
		return true, ""
	}
}

func MinFileSize[T core.Model](min uint64) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				if uint64(fh.Size) < min {
					return false, "File size must not exceed " + strconv.FormatUint(min, 10) + " bytes"
				}
			}
		}
		return true, ""
	}
}

func BlockedExtensions[T core.Model](extensions ...string) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				ext := strings.ToLower(filepath.Ext(fh.Filename))

				for _, blocked := range extensions {
					if ext == strings.ToLower(blocked) {
						return false, "File extension must be one of: " + strings.Join(extensions, ", ") + ""
					}
				}
			}
		}
		return true, ""
	}
}

func AllowedExtensions[T core.Model](extensions ...string) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				ext := strings.ToLower(filepath.Ext(fh.Filename))
				allowed := false
				for _, allowedExt := range extensions {
					if ext == strings.ToLower(allowedExt) {
						allowed = true
						break
					}
				}
				if !allowed {
					return false, "File extension must be one of: " + strings.Join(extensions, ", ") + ""
				}
			}
		}
		return true, ""
	}
}

func FileMimeTypes[T core.Model](mimeTypes ...string) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		for _, fileHeaders := range files {
			for _, fh := range fileHeaders {
				for _, blocked := range mimeTypes {
					if fh.Header.Get("Content-Type") == blocked {
						return false, "File mime type must be one of: " + strings.Join(mimeTypes, ", ") + ""
					}
				}
			}
		}
		return true, ""
	}
}

func FileCount[T core.Model](count int) FileValidationCallback[T] {
	return func(ctx *context.FieldContext[T], files map[string][]*multipart.FileHeader) (bool, string) {
		if len(files) != count {
			return false, "Must have exactly " + strconv.Itoa(count) + " files"
		}
		return true, ""
	}
}
