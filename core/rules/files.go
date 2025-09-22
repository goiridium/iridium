package rules

import (
	"path/filepath"
	"strings"

	"github.com/asosick/iridium/core/context"
)

// Go
type FileMeta struct {
	Size   int64
	Name   string
	Mime   string
	Width  int
	Height int
}
type GetFiles[Context context.CustomContext] func(ctx Context, field string) ([]FileMeta, bool)

func FileBetween[Context context.CustomContext](min, max int64, field string, files GetFiles[Context]) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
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
func Dimensions[Context context.CustomContext](field string, files GetFiles[Context], maxW, maxH int) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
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
func Extensions[Context context.CustomContext](field string, files GetFiles[Context], exts ...string) ValidationCallback[Context] {
	allow := setOf(exts...)
	return func(ctx Context, _ []string) (bool, string) {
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
func FileRule[Context context.CustomContext](field string, files GetFiles[Context]) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
		_, ok := files(ctx, field)
		if !ok {
			return false, "File is required"
		}
		return true, ""
	}
}
func ImageRule[Context context.CustomContext](field string, files GetFiles[Context]) ValidationCallback[Context] { // mime starts with image/
	return func(ctx Context, _ []string) (bool, string) {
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
func FileMax[Context context.CustomContext](max int64, field string, files GetFiles[Context]) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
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
func MimeTypes[Context context.CustomContext](field string, files GetFiles[Context], mimes ...string) ValidationCallback[Context] {
	allow := setOf(mimes...)
	return func(ctx Context, _ []string) (bool, string) {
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
func MimeTypeByExtension[Context context.CustomContext](field string, files GetFiles[Context], mapExtToMime map[string]string) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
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
func FileSize[Context context.CustomContext](exact int64, field string, files GetFiles[Context]) ValidationCallback[Context] {
	return func(ctx Context, _ []string) (bool, string) {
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
