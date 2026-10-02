package rules

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

type FileRuleData interface {
	GetExtension() string
	GetName() string
	GetSize() int64
	GetMIMEType() string
}

type RuleValidationCallback func(
	ctx ctxRules.ICtxRule,
	files []FileRuleData,
) error

type FileRule struct {
	// ValidationCallback refuses an upload by returning NewValidationError
	// with a message for the user. Any other error is the server's: it is
	// logged and the upload is answered with a generic "Bad request".
	ValidationCallback RuleValidationCallback
	// PerFile marks a rule that judges each file on its own (size, type,
	// name). An upload field runs it on the new upload only; files already
	// stored were checked when they were uploaded. Other rules see the whole
	// set, such as the field's stored files plus the new upload.
	PerFile bool
}

func MaxFileSize(sizeBytes int64) *FileRule {
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if f.GetSize() > sizeBytes {
					return NewValidationError(i18n.T(ctx, "validation.file_size_max", readableSize(ctx, sizeBytes)))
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
				return NewValidationError(i18n.T(ctx, "validation.directory_size_max", readableSize(ctx, bytes)))
			}
			return nil
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		PerFile: true,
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
		PerFile: true,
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

func AllowedMIMETypes(mimeTypes []string) *FileRule {
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if !slices.Contains(mimeTypes, f.GetMIMEType()) {
					return NewValidationError(i18n.T(ctx, "validation.file_mime_not_allowed", f.GetMIMEType()))
				}
			}
			return nil
		},
	}
}

func MaxFilenameLength(length int) *FileRule {
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				// Characters, as the uploader counts them, not bytes.
				if utf8.RuneCountInString(f.GetName()) > length {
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

// sizeUnits are the translation keys of the units readableSize writes, each
// 1024 times the one before.
var sizeUnits = []string{"ui.size.bytes", "ui.size.kilobytes", "ui.size.megabytes", "ui.size.gigabytes", "ui.size.terabytes"}

// readableSize writes a size as the user reads it: in the largest unit it is
// at least one of, with at most one decimal, in the locale's words and
// decimal separator ("5 MB", "1,5 Mo").
func readableSize(ctx ctxRules.ICtxRule, bytes int64) string {
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(sizeUnits)-1 {
		value /= 1024
		unit++
	}
	number := strconv.FormatFloat(math.Round(value*10)/10, 'f', -1, 64)
	if separator := i18n.T(ctx, "ui.number.decimal_separator"); separator != "" && separator != "." {
		number = strings.Replace(number, ".", separator, 1)
	}
	return i18n.T(ctx, sizeUnits[unit], number)
}
