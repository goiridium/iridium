package helpers

import (
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/collections"
)

type FormData struct {
	Values url.Values
	Files  map[string][]*multipart.FileHeader
	// TouchedFields keeps track of which fields on the form the user has interacted with
	// This is required, to ensure validation messages don't disappear after a user has seen them, unless the user
	// has already fixed the validation error.
	TouchedFields collections.Set[string]
}

func GetFormData(r *http.Request) (*FormData, error) {
	// Handle multipart forms (file uploads)
	if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(config.Config.MultiPartFormSizeBytes); err != nil {
			return nil, err
		}

		values := r.MultipartForm.Value
		if values == nil {
			values = make(url.Values)
		}

		return &FormData{
			Values:        values,
			Files:         r.MultipartForm.File,
			TouchedFields: extractTouchedFields(r.PostForm),
		}, nil
	}

	// Handle regular forms
	if err := r.ParseForm(); err != nil {
		return nil, err
	}

	// Extract our touched fields

	values := r.PostForm
	if values == nil {
		values = make(url.Values)
	}

	return &FormData{
		Values:        values,
		Files:         make(map[string][]*multipart.FileHeader),
		TouchedFields: extractTouchedFields(r.PostForm),
	}, nil
}

func extractTouchedFields(values url.Values) collections.Set[string] {
	raw := values.Get("_touched")
	if raw == "" {
		return collections.SetOf[string]()
	}
	// Trim whitespace around each token so ` name` does not silently fail to
	// match any registered field. Empty tokens are discarded.
	parts := strings.Split(raw, ",")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		cleaned = append(cleaned, p)
	}
	return collections.SetOf[string](cleaned...)
}

func (f *FormData) GetFieldsToValidate(additionalField ...string) []string {
	return collections.SetOf[string](additionalField...).Union(f.TouchedFields).ToSlice()
}
