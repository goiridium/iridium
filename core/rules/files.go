package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

type FileRuleData interface {
	GetExtension() string
	GetName() string
	GetSize() int64
	GetMimeType() string
}

type RuleValidationCallback func(
	ctx ctxRules.ICtxRule,
	files []FileRuleData,
) *ValidationError

type FileRule struct {
	ValidationCallback RuleValidationCallback
}

func MaxFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			for _, f := range files {
				if f.GetSize() > sizeBytes {
					return NewValidationError(fmt.Sprintf("File size exceeds maximum allowed (%d bytes)", sizeBytes))
				}
			}
			return nil
		},
	}

}

func MaxFileCount(count int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			if len(files) > count {
				return NewValidationError(fmt.Sprintf("Maximum file count exceeded (%d)", count))
			}
			return nil
		},
	}
}

func MaxDirSizeBytes(bytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			var size int64
			for _, f := range files {
				size += f.GetSize()
			}
			if size > bytes {
				return NewValidationError(fmt.Sprintf("Maximum directory size exceeded (%d bytes)", bytes))
			}
			return nil
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if !slices.Contains(extensions, ext) {
					return NewValidationError(fmt.Sprintf("File extension of %s not allowed", f.GetExtension()))
				}
			}
			return nil
		},
	}
}

func BlockedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if slices.Contains(extensions, ext) {
					return NewValidationError(fmt.Sprintf("File extension of %s not allowed", f.GetExtension()))
				}
			}
			return nil
		},
	}
}

func AllowedMimeTypes(mimeTypes []string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			for _, f := range files {
				if !slices.Contains(mimeTypes, f.GetMimeType()) {
					return NewValidationError(fmt.Sprintf("File mime type of %s not allowed", f.GetMimeType()))
				}
			}
			return nil
		},
	}
}

func MaxFileNameLength(length int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) *ValidationError {
			for _, f := range files {
				if len(f.GetName()) > length {
					return NewValidationError(fmt.Sprintf("File name exceeds maximum allowed length (%d characters)", length))
				}
			}
			return nil
		},
	}
}

var extensionAliases = map[string]string{
	"jpeg": "jpg",
	"jpe":  "jpg",
	"tif":  "tiff",
	"tgz":  "tar",
	"yml":  "yaml",
}

func normalizeExtension(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if strings.HasPrefix(ext, ".") {
		ext = ext[1:]
	}
	if alias, ok := extensionAliases[ext]; ok {
		ext = alias
	}
	return ext
}

func normalizeExtensions(extensions []string) []string {
	normalized := make([]string, len(extensions))
	for i, ext := range extensions {
		normalized[i] = normalizeExtension(ext)
	}
	return normalized
}
