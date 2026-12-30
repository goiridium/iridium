package rules

import (
	"slices"
	"strings"

	"github.com/goiridium/iridium/i18n"
)

// usualExtension names the types declaredExtensions doesn't list by the
// extension their files usually have.
var usualExtension = map[string]string{
	"application/pdf":              "pdf",
	"application/rtf":              "rtf",
	"text/rtf":                     "rtf",
	"text/plain":                   "txt",
	"text/html":                    "html",
	"text/css":                     "css",
	"text/javascript":              "js",
	"application/javascript":       "js",
	"text/xml":                     "xml",
	"text/yaml":                    "yaml",
	"application/yaml":             "yaml",
	"application/x-yaml":           "yaml",
	"application/zip":              "zip",
	"application/gzip":             "gz",
	"application/x-gzip":           "gz",
	"application/x-tar":            "tar",
	"application/x-7z-compressed":  "7z",
	"application/vnd.rar":          "rar",
	"application/x-rar-compressed": "rar",
	"image/jpeg":                   "jpg",
	"image/jpg":                    "jpg",
	"image/png":                    "png",
	"image/gif":                    "gif",
	"image/webp":                   "webp",
	"image/avif":                   "avif",
	"image/bmp":                    "bmp",
	"image/tiff":                   "tiff",
	"image/heic":                   "heic",
	"image/heif":                   "heif",
	"image/x-icon":                 "ico",
	"image/vnd.microsoft.icon":     "ico",
	"audio/mpeg":                   "mp3",
	"audio/mp3":                    "mp3",
	"audio/wav":                    "wav",
	"audio/x-wav":                  "wav",
	"audio/wave":                   "wav",
	"audio/ogg":                    "ogg",
	"audio/aac":                    "aac",
	"audio/flac":                   "flac",
	"audio/mp4":                    "m4a",
	"audio/x-m4a":                  "m4a",
	"video/mp4":                    "mp4",
	"video/mpeg":                   "mpeg",
	"video/webm":                   "webm",
	"video/ogg":                    "ogv",
	"video/quicktime":              "mov",
	"video/x-msvideo":              "avi",
	"video/x-matroska":             "mkv",
}

// wildcardNames are the translation keys of the wildcards' names.
var wildcardNames = map[string]string{
	"image/*": "fields.file.images",
	"video/*": "fields.file.videos",
	"audio/*": "fields.file.audio",
	"text/*":  "fields.file.text",
}

// FileTypeNames names MIME types for the person choosing a file: a type by the
// extension its files have (".pdf"), a wildcard in words ("images", in ctx's
// language), and a type without either by its MIME type. A name that several
// types share is listed once.
func FileTypeNames(ctx any, mimeTypes []string) []string {
	names := make([]string, 0, len(mimeTypes))
	for _, declared := range mimeTypes {
		if name := fileTypeName(ctx, declared); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func fileTypeName(ctx any, declared string) string {
	mimeType := mediaType(declared)
	if extensions := declaredExtensions[mimeType]; len(extensions) > 0 {
		return "." + extensions[0]
	}
	if extension := usualExtension[mimeType]; extension != "" {
		return "." + extension
	}
	if key := wildcardNames[mimeType]; key != "" {
		return i18n.T(ctx, key)
	}
	return strings.TrimSpace(declared)
}
