package rules

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/i18n"
)

type FileRuleData interface {
	GetExtension() string
	GetName() string
	GetSize() int64
	GetMIMEType() string
}

type RuleValidationCallback func(
	ctx ctxrules.ICtxRule,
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
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if f.GetSize() > sizeBytes {
					return NewValidationError(Message(ctx, "validation.file_size_max", readableSize(ctx, sizeBytes)))
				}
			}
			return nil
		},
	}

}

func MaxFileCount(count int) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			if len(files) > count {
				return NewValidationError(Message(ctx, "validation.file_count_max", count))
			}
			return nil
		},
	}
}

func MaxDirSizeBytes(bytes int64) *FileRule {
	return &FileRule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			var size int64
			for _, f := range files {
				size += f.GetSize()
			}
			if size > bytes {
				return NewValidationError(Message(ctx, "validation.directory_size_max", readableSize(ctx, bytes)))
			}
			return nil
		},
	}
}

func AllowedExtensions(extensions []string) *FileRule {
	extensions = normalizeExtensions(extensions)
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if !slices.Contains(extensions, ext) {
					return NewValidationError(Message(ctx, "validation.file_extension_not_allowed", f.GetExtension()))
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
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				ext := normalizeExtension(f.GetExtension())
				if slices.Contains(extensions, ext) {
					return NewValidationError(Message(ctx, "validation.file_extension_not_allowed", f.GetExtension()))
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
// Content sniffing names some formats differently or can't tell them apart,
// so a declared type also allows its sniffed name: text formats (text/csv,
// application/json, ...) allow plain text, XML formats (image/svg+xml,
// application/xml) XML or plain text, Office Open XML, OpenDocument and EPUB
// files a zip archive, and legacy Office files (application/msword,
// application/vnd.ms-excel, ...) any binary data. A file matched only through
// one of those generic names (plain text, XML, a zip archive, binary data)
// must also have one of the declared type's usual extensions (.csv, .json,
// .svg, .docx, .doc, ...): application/msword takes a .doc file but not a
// program, and the xlsx type a .xlsx file but not any zip archive. The message
// lists names, the words the user knows the types by, or their FileTypeNames
// when it is given none.
func AllowedMIMETypes(mimeTypes []string, names ...string) *FileRule {
	return &FileRule{
		PerFile: true,
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				if mimeTypeAllowed(f.GetMIMEType(), f.GetExtension(), mimeTypes) {
					continue
				}
				taken := names
				if len(taken) == 0 {
					taken = FileTypeNames(ctx, mimeTypes)
				}
				return NewValidationError(Message(ctx, "validation.file_mime_not_allowed", strings.Join(taken, ", ")))
			}
			return nil
		},
	}
}

// Formats http.DetectContentType reports under another name: the value lists
// the sniffed types that stand for the key.
var sniffedAs = map[string][]string{
	// Text formats sniff as plain text (or XML).
	"text/csv":                  {"text/plain"},
	"text/tab-separated-values": {"text/plain"},
	"text/markdown":             {"text/plain"},
	"text/calendar":             {"text/plain"},
	"application/json":          {"text/plain"},
	"application/ld+json":       {"text/plain"},
	"application/x-ndjson":      {"text/plain"},
	"application/xml":           {"text/xml", "text/plain"},
	"image/svg+xml":             {"text/xml", "text/plain"},
	// Office Open XML, OpenDocument and EPUB files are zip archives.
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   {"application/zip"},
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         {"application/zip"},
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": {"application/zip"},
	"application/vnd.oasis.opendocument.text":                                   {"application/zip"},
	"application/vnd.oasis.opendocument.spreadsheet":                            {"application/zip"},
	"application/vnd.oasis.opendocument.presentation":                           {"application/zip"},
	"application/epub+zip":         {"application/zip"},
	"application/x-zip-compressed": {"application/zip"},
	// Legacy Office files can't be told from other binary data.
	"application/msword":            {"application/octet-stream"},
	"application/vnd.ms-excel":      {"application/octet-stream"},
	"application/vnd.ms-powerpoint": {"application/octet-stream"},
	// Other names for the same formats.
	"application/gzip": {"application/x-gzip"},
	"audio/wav":        {"audio/wave"},
	"audio/x-wav":      {"audio/wave"},
	"audio/ogg":        {"application/ogg"},
	"video/ogg":        {"application/ogg"},
	"audio/mp3":        {"audio/mpeg"},
	"image/jpg":        {"image/jpeg"},
}

// Sniffed types too generic for a "type/*" wildcard to accept through an
// alias: "image/*" must not take any text file because SVG sniffs as text.
var genericSniffedTypes = []string{"text/plain", "text/xml", "application/octet-stream", "application/zip"}

// The usual extensions of the declared types that sniff under a generic
// name. A match through that name needs one of them: plain text, a zip
// archive or binary data says nothing about which format a file holds.
var declaredExtensions = map[string][]string{
	"text/csv":                  {"csv"},
	"text/tab-separated-values": {"tsv", "tab"},
	"text/markdown":             {"md", "markdown"},
	"text/calendar":             {"ics", "ifb"},
	"application/json":          {"json"},
	"application/ld+json":       {"jsonld"},
	"application/x-ndjson":      {"ndjson", "jsonl"},
	"application/xml":           {"xml"},
	"image/svg+xml":             {"svg"},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   {"docx"},
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         {"xlsx"},
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": {"pptx"},
	"application/vnd.oasis.opendocument.text":                                   {"odt"},
	"application/vnd.oasis.opendocument.spreadsheet":                            {"ods"},
	"application/vnd.oasis.opendocument.presentation":                           {"odp"},
	"application/epub+zip":          {"epub"},
	"application/x-zip-compressed":  {"zip"},
	"application/msword":            {"doc", "dot"},
	"application/vnd.ms-excel":      {"xls", "xlt"},
	"application/vnd.ms-powerpoint": {"ppt", "pot", "pps"},
}

func mimeTypeAllowed(sniffed, extension string, allowed []string) bool {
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
			if wildcardAllows(strings.TrimSuffix(candidate, "*"), sniffed) {
				return true
			}
		case slices.Contains(sniffedAs[candidate], sniffed) && aliasAllows(candidate, sniffed, extension):
			return true
		}
	}
	return false
}

// aliasAllows reports whether a file sniffed under another name of declared
// is a declared file: always for a specific name (audio/wave for audio/wav),
// and for a generic one only with one of declared's extensions.
func aliasAllows(declared, sniffed, extension string) bool {
	if !slices.Contains(genericSniffedTypes, sniffed) {
		return true
	}
	return slices.Contains(declaredExtensions[declared], normalizeExtension(extension))
}

// wildcardAllows reports whether "<prefix>*" allows sniffed: a type under
// prefix, or the sniffed name of one (audio/ogg sniffs as application/ogg).
func wildcardAllows(prefix, sniffed string) bool {
	if strings.HasPrefix(sniffed, prefix) {
		return true
	}
	if slices.Contains(genericSniffedTypes, sniffed) {
		return false
	}
	for declared, aliases := range sniffedAs {
		if strings.HasPrefix(declared, prefix) && slices.Contains(aliases, sniffed) {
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
		ValidationCallback: func(ctx ctxrules.ICtxRule, files []FileRuleData) error {
			for _, f := range files {
				// Characters, as the uploader counts them, not bytes.
				if utf8.RuneCountInString(f.GetName()) > length {
					return NewValidationError(Message(ctx, "validation.file_name_max_length", length))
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
func readableSize(ctx any, bytes int64) string {
	return roundedSize(ctx, bytes, math.Round)
}

func roundedSize(ctx any, bytes int64, round func(float64) float64) string {
	value := float64(bytes)
	unit := 0
	for value >= 1024 && unit < len(sizeUnits)-1 {
		value /= 1024
		unit++
	}
	number := strconv.FormatFloat(round(value*10)/10, 'f', -1, 64)
	if separator := i18n.T(ctx, "ui.number.decimal_separator"); separator != "" && separator != "." {
		number = strings.Replace(number, ".", separator, 1)
	}
	if bytes == 1 {
		return i18n.T(ctx, "ui.size.bytes_one")
	}
	return i18n.T(ctx, sizeUnits[unit], number)
}

// TooLongMessage is the validation message for a value of size bytes, more than
// the limit bytes a form holds of one. The size is rounded up and the limit
// down, so a value just over the limit doesn't read as just as long.
func TooLongMessage(ctx any, size, limit int) string {
	return Message(ctx, "validation.max_bytes", roundedSize(ctx, int64(size), math.Ceil), roundedSize(ctx, int64(limit), math.Floor))
}
