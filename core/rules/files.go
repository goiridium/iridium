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
) (bool, []string)

type FileRule struct {
	ValidationCallback RuleValidationCallback
}

func MaxFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			for _, f := range files {
				if f.GetSize() > sizeBytes {
					return false, []string{fmt.Sprintf("File size exceeds maximum allowed (%d bytes)", sizeBytes)}
				}
			}
			return true, nil
		},
	}

}

func MaxFileCount(count int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			if len(files) > count {
				return false, []string{fmt.Sprintf("Maximum file count exceeded (%d)", count)}
			}
			return true, []string{}
		},
	}
}

func MaxDirSizeBytes(bytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			var size int64
			for _, f := range files {
				size += f.GetSize()
			}
			if size > bytes {
				return false, []string{fmt.Sprintf("Maximum directory size exceeded (%d bytes)", bytes)}
			}
			return true, []string{}
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if !slices.Contains(extensions, ext) {
					return false, []string{fmt.Sprintf("File extension of %s not allowed", f.GetExtension())}
				}
			}
			return true, nil
		},
	}
}

func BlockedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if slices.Contains(extensions, ext) {
					return false, []string{fmt.Sprintf("File extension of %s not allowed", f.GetExtension())}
				}
			}
			return true, nil
		},
	}
}

func AllowedMimeTypes(mimeTypes []string) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			for _, f := range files {
				if !slices.Contains(mimeTypes, f.GetMimeType()) {
					return false, []string{fmt.Sprintf("File mime type of %s not allowed", f.GetMimeType())}
				}
			}
			return true, nil
		},
	}
}

func MaxFileNameLength(length int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) (bool, []string) {
			for _, f := range files {
				if len(f.GetName()) > length {
					return false, []string{fmt.Sprintf("File name exceeds maximum allowed length (%d characters)", length)}
				}
			}
			return true, nil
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
