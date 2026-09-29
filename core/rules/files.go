package rules

import (
	"slices"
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

// AllowedMIMETypes refuses files whose sniffed content type (see
// files.ExtractMetadata) is not one of mimeTypes. Types are compared as a
// browser's accept list reads them: without parameters ("text/plain" matches
// "text/plain; charset=utf-8") and with "type/*" wildcards ("image/*").
// Content sniffing can't tell text formats apart, so a text format allows
// sniffed plain text (text/csv, application/json, text/markdown, ...) and an
// XML format allows sniffed XML or plain text (image/svg+xml,
// application/xml). Pair those with AllowedExtensions to limit the names.
func AllowedMIMETypes(mimeTypes []string) *FileRule {
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if !mimeTypeAllowed(f.GetMIMEType(), mimeTypes) {
					return NewValidationError(i18n.T(ctx, "validation.file_mime_not_allowed", f.GetMIMEType()))
				}
			}
			return nil
		},
	}
}

// Formats http.DetectContentType reports as the value's sniffed type.
var sniffedAs = map[string][]string{
	"text/csv":                  {"text/plain"},
	"text/tab-separated-values": {"text/plain"},
	"text/markdown":             {"text/plain"},
	"text/calendar":             {"text/plain"},
	"application/json":          {"text/plain"},
	"application/ld+json":       {"text/plain"},
	"application/x-ndjson":      {"text/plain"},
	"application/xml":           {"text/xml", "text/plain"},
	"image/svg+xml":             {"text/xml", "text/plain"},
}

func mimeTypeAllowed(sniffed string, allowed []string) bool {
	sniffed = mediaType(sniffed)
	if sniffed == "" {
		return false
	}
	for _, candidate := range allowed {
		candidate = mediaType(candidate)
		switch {
		case candidate == "":
			continue
		case candidate == sniffed, candidate == "*/*":
			return true
		case strings.HasSuffix(candidate, "/*"):
			if strings.HasPrefix(sniffed, strings.TrimSuffix(candidate, "*")) {
				return true
			}
		case slices.Contains(sniffedAs[candidate], sniffed):
			return true
		}
	}
	return false
}

// mediaType returns value's type/subtype in lower case, without parameters.
func mediaType(value string) string {
	value, _, _ = strings.Cut(value, ";")
	return strings.ToLower(strings.TrimSpace(value))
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
