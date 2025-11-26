package rules

import (
	"path/filepath"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
)

// TODO - update when file support in application

// Go
type FileMeta struct {
	Size   int64
	Name   string
	Mime   string
	Width  int
	Height int
}
type GetFiles[M core.Model] func(ctx *context.FieldContext[M], field string) ([]FileMeta, bool)

func FileBetween[M core.Model](min, max int64, field string, files GetFiles[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		var total int64
		for _, f := range fs {
			total += f.Size
		}
		if total < min || total > max {
			return false, "File size must be between limits"
		}
		return true, ""
	}
}
func Dimensions[M core.Model](field string, files GetFiles[M], maxW, maxH int) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			if f.Width > maxW || f.Height > maxH {
				return false, "Image dimensions too large"
			}
		}
		return true, ""
	}
}
func Extensions[M core.Model](field string, files GetFiles[M], exts ...string) ValidationCallback[M] {
	allow := collections.SetOf(exts...)
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			_, ok := allow[strings.ToLower(f.Mime)]

			if !ok {
				return false, "Invalid extension"
			}
		}
		return true, ""
	}
}
func FileRule[M core.Model](field string, files GetFiles[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		_, ok := files(ctx, field)
		if !ok {
			return false, "File is required"
		}
		return true, ""
	}
}
func ImageRule[M core.Model](field string, files GetFiles[M]) ValidationCallback[M] { // mime starts with image/
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			if !strings.HasPrefix(f.Mime, "image/") {
				return false, "Must be an image"
			}
		}
		return true, ""
	}
}
func FileMax[M core.Model](max int64, field string, files GetFiles[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			if f.Size > max {
				return false, "File too large"
			}
		}
		return true, ""
	}
}
func MimeTypes[M core.Model](field string, files GetFiles[M], mimes ...string) ValidationCallback[M] {
	allow := collections.SetOf(mimes...)
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			_, ok := allow[strings.ToLower(f.Mime)]
			if !ok {
				return false, "Invalid mime type"
			}
		}
		return true, ""
	}
}
func MimeTypeByExtension[M core.Model](field string, files GetFiles[M], mapExtToMime map[string]string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			if mapExtToMime[strings.ToLower(filepath.Ext(f.Name))] != strings.ToLower(f.Mime) {
				return false, "Mime does not match extension"
			}
		}
		return true, ""
	}
}
func FileSize[M core.Model](exact int64, field string, files GetFiles[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], _ []string) (bool, string) {
		fs, ok := files(ctx, field)
		if !ok {
			return true, ""
		}
		for _, f := range fs {
			if f.Size != exact {
				return false, "Invalid file size"
			}
		}
		return true, ""
	}
}
