package rules

import (
	"slices"
	"strings"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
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
) error

type FileRule struct {
	ValidationCallback RuleValidationCallback
}

func MaxFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if f.GetSize() > sizeBytes {
					return NewValidationError(i18n.T(ctx, "validation.file_size_max", sizeBytes))
				}
			}
			return nil
		},
	}

}

func MaxFileCount(count int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			if len(files) > count {
				return NewValidationError(i18n.T(ctx, "validation.file_count_max", count))
			}
			return nil
		},
	}
}

func MaxDirSizeBytes(bytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			var size int64
			for _, f := range files {
				size += f.GetSize()
			}
			if size > bytes {
				return NewValidationError(i18n.T(ctx, "validation.directory_size_max", bytes))
			}
			return nil
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if !slices.Contains(extensions, ext) {
					return NewValidationError(i18n.T(ctx, "validation.file_extension_not_allowed", f.GetExtension()))
				}
			}
			return nil
		},
	}
}

func BlockedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if slices.Contains(extensions, ext) {
					return NewValidationError(i18n.T(ctx, "validation.file_extension_not_allowed", f.GetExtension()))
				}
			}
			return nil
		},
	}
}

func AllowedMimeTypes(mimeTypes []string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if !slices.Contains(mimeTypes, f.GetMimeType()) {
					return NewValidationError(i18n.T(ctx, "validation.file_mime_not_allowed", f.GetMimeType()))
				}
			}
			return nil
		},
	}
}

func MaxFilenameLength(length int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if len(f.GetName()) > length {
					return NewValidationError(i18n.T(ctx, "validation.file_name_max_length", length))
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
