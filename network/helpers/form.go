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

// GetFormData will return the current requests form data including files
// Its passed the current request as well as acceptedFields. acceptedFields
// are used to filter out any unwanted form data that may be sent by the client. Unwanted information
// is such that does not map to a field defined on the form that is not readonly/disabled.
// This prevents attackers attempting to overwrite fields by guessing the underlying struct's fields.
func GetFormData(r *http.Request, acceptedFields collections.Set[string]) (*FormData, error) {
	// Handle multipart forms (file uploads)
	if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(config.Config.MultiPartFormSizeBytes); err != nil {
			return nil, err
		}

		return &FormData{
			Values:        r.MultipartForm.Value,
			Files:         r.MultipartForm.File,
			TouchedFields: extractTouchedFields(r.PostForm),
		}, nil
	}

	// Handle regular forms
	if err := r.ParseForm(); err != nil {
		return nil, err
	}

	// Remove any unwanted keys due to a malicious request.
	for key, _ := range r.PostForm {
		if !acceptedFields.Contains(key) {
			delete(r.PostForm, key)
		}
	}

	// Extract our touched fields

	return &FormData{
		Values:        r.PostForm,
		Files:         make(map[string][]*multipart.FileHeader),
		TouchedFields: extractTouchedFields(r.PostForm),
	}, nil
}

func extractTouchedFields(values url.Values) collections.Set[string] {
	values.Get("_touched")
	return collections.SetOf[string](strings.Split(values.Get("_touched"), ",")...)
}

func (f *FormData) GetFieldsToValidate(additionalField ...string) []string {
	return collections.SetOf[string](additionalField...).Union(f.TouchedFields).ToSlice()
}
