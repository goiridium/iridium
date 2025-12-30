package rules

import (
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/files"
)

type FileValidationCallback[T core.Model] = func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string)

var PathTraversalRejections = []string{"..", "/", "\\"}

func RejectFilePaths[T core.Model]() FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			for _, path := range PathTraversalRejections {
				if strings.Contains(fh.FileHeader.Filename, path) {
					return false, "invalid filename"
				}
			}
		}
		return true, ""
	}
}

func MaxFileSize[T core.Model](max uint64) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			if uint64(fh.SizeBytes) > max {
				return false, "File size must not exceed " + strconv.FormatUint(max, 10) + " bytes"
			}

		}
		return true, ""
	}
}

func MinFileSize[T core.Model](min uint64) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			if uint64(fh.SizeBytes) < min {
				return false, "File size must not exceed " + strconv.FormatUint(min, 10) + " bytes"
			}

		}
		return true, ""
	}
}

func UnSafeBlockedExtensions[T core.Model](extensions ...string) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			ext := strings.ToLower(fh.ExtensionUnSafe)

			for _, blocked := range extensions {
				if ext == strings.ToLower(blocked) {
					return false, "File extension must be one of: " + strings.Join(extensions, ", ") + ""
				}
			}

		}
		return true, ""
	}
}

func UnSafeAllowedExtensions[T core.Model](extensions ...string) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			ext := strings.ToLower(fh.ExtensionUnSafe)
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
		return true, ""
	}
}

func FileMimeTypes[T core.Model](mimeTypes ...string) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		for _, fh := range files {
			for _, blocked := range mimeTypes {
				if fh.MimeType == blocked {
					return false, "File mime type must be one of: " + strings.Join(mimeTypes, ", ") + ""
				}
			}

		}
		return true, ""
	}
}

func FileCount[T core.Model](count int) FileValidationCallback[T] {
	return func(ctx *ctxPage.FieldContext[T], files []*files.FileMetadata) (bool, string) {
		if len(files) != count {
			return false, "Must have exactly " + strconv.Itoa(count) + " files"
		}
		return true, ""
	}
}
