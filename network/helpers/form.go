package helpers

import (
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/logger"
)

const (
	StateFieldName      = "_iridium_state"
	MetaFieldName       = "_iridium_meta"
	StateHeaderName     = "X-Iridium-State"
	RequestIDHeaderName = "X-Iridium-Request-ID"
)

type FormData struct {
	Values     url.Values
	Files      map[string][]*multipart.FileHeader
	StateToken string
	HasState   bool
	Meta       formstate.SubmissionMeta
	HasMeta    bool
}

// defaultFormBodyBytes is the body and memory limit of a form when the config
// sets none.
const defaultFormBodyBytes = 32 << 20

// maxURLEncodedBodyBytes is net/http's own limit on a URL-encoded body, which
// is read into memory whole. net/http drops it for a body that is capped
// already, so ParseRequestForm keeps it.
const maxURLEncodedBodyBytes = 10 << 20

// ParseRequestForm parses r's query and its URL-encoded or multipart body into
// r.Form, r.PostForm and r.MultipartForm, reading no more of the body than the
// config's MaxMultiPartFormSizeBytes (and no more than 10MB of a URL-encoded
// body). A longer body is refused with an error whose HTTPStatus is 413. A
// form parsed already is not parsed again.
func ParseRequestForm(r *http.Request) error {
	if r == nil {
		return errors.New("form request is nil")
	}
	multipartBody := isMultipartForm(r)
	limit := maxFormBodyBytes()
	if !multipartBody && limit > maxURLEncodedBodyBytes {
		limit = maxURLEncodedBodyBytes
	}
	if r.Body != nil && r.Body != http.NoBody {
		r.Body = http.MaxBytesReader(nil, r.Body, limit)
	}
	if r.ContentLength > limit {
		return &requestTooLargeError{limit: limit}
	}
	var err error
	if multipartBody {
		err = r.ParseMultipartForm(formMemoryBytes())
	} else {
		err = r.ParseForm()
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return &requestTooLargeError{limit: limit}
	}
	return err
}

// requestTooLargeError refuses a body longer than ParseRequestForm reads.
type requestTooLargeError struct {
	limit int64
}

func (e *requestTooLargeError) Error() string {
	return fmt.Sprintf("request body is larger than %d bytes", e.limit)
}

func (e *requestTooLargeError) HTTPStatus() int        { return http.StatusRequestEntityTooLarge }
func (e *requestTooLargeError) TranslationKey() string { return "errors.request_too_large" }

func isMultipartForm(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mediaType == "multipart/form-data"
}

// maxFormBodyBytes is MaxMultiPartFormSizeBytes, or MultiPartFormSizeBytes
// when it is unset.
func maxFormBodyBytes() int64 {
	if config.Config != nil {
		if config.Config.MaxMultiPartFormSizeBytes > 0 {
			return config.Config.MaxMultiPartFormSizeBytes
		}
		if config.Config.MultiPartFormSizeBytes > 0 {
			return config.Config.MultiPartFormSizeBytes
		}
	}
	return defaultFormBodyBytes
}

// formMemoryBytes is how much of a multipart body is held in memory; the rest
// goes to temporary files.
func formMemoryBytes() int64 {
	if config.Config != nil && config.Config.MultiPartFormSizeBytes > 0 {
		return config.Config.MultiPartFormSizeBytes
	}
	return defaultFormBodyBytes
}

func GetFormData(r *http.Request) (*FormData, error) {
	if r == nil {
		return nil, errors.New("form request is nil")
	}
	if err := ParseRequestForm(r); err != nil {
		logFormTransportRejection(r, "form parse", err)
		return nil, err
	}

	// Handle multipart forms (file uploads)
	if isMultipartForm(r) {
		data, err := buildFormData(cloneFormValues(r.MultipartForm.Value), r.MultipartForm.File)
		if err != nil {
			logFormTransportRejection(r, "form transport", err)
			return nil, err
		}
		data, err = applyStateHeader(r, data)
		if err != nil {
			logFormTransportRejection(r, "state transport", err)
			return nil, formstate.NewFailure(formstate.FailureInvalid)
		}
		return data, nil
	}

	// Handle regular forms
	data, err := buildFormData(cloneFormValues(r.PostForm), make(map[string][]*multipart.FileHeader))
	if err != nil {
		logFormTransportRejection(r, "form transport", err)
		return nil, err
	}
	data, err = applyStateHeader(r, data)
	if err != nil {
		logFormTransportRejection(r, "state transport", err)
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}
	return data, nil
}

func logFormTransportRejection(r *http.Request, stage string, err error) {
	requestID := "-"
	if r != nil {
		requestID = diagnosticTransportValue(r.Header.Get(RequestIDHeaderName))
	}
	logger.Debug("form state rejected request=%s stage=%s reason=transport error=%T", requestID, diagnosticTransportValue(stage), err)
}

func diagnosticTransportValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	var builder strings.Builder
	for _, char := range value {
		if builder.Len() >= 96 {
			break
		}
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			builder.WriteRune(char)
		case strings.ContainsRune("-_.:/", char):
			builder.WriteRune(char)
		default:
			builder.WriteByte('_')
		}
	}
	if builder.Len() == 0 {
		return "-"
	}
	return builder.String()
}

// applyStateHeader supports the FilePond GET path, which cannot send a form
// body. It is deliberately limited to the same opaque checkpoint value used
// by the hidden form field and rejects disagreement rather than choosing one.
func applyStateHeader(r *http.Request, data *FormData) (*FormData, error) {
	if r == nil || data == nil {
		return data, nil
	}
	headerToken := strings.TrimSpace(r.Header.Get(StateHeaderName))
	if headerToken == "" {
		return data, nil
	}
	if data.HasState && data.StateToken != headerToken {
		return nil, errors.New("conflicting form state transport")
	}
	data.StateToken = headerToken
	data.HasState = true
	return data, nil
}

func buildFormData(values url.Values, files map[string][]*multipart.FileHeader) (*FormData, error) {
	if values == nil {
		values = make(url.Values)
	}

	stateToken, hasState, meta, hasMeta, err := parseFormTransport(values)
	if err != nil {
		return nil, err
	}

	delete(values, StateFieldName)
	delete(values, MetaFieldName)
	limits := formstate.DefaultLimits()
	if config.Config != nil {
		limits = config.Config.FormStateLimits
	}
	if err := formstate.ValidateSubmittedValues(values, limits); err != nil {
		if errors.Is(err, formstate.ErrTooLarge) {
			return nil, formstate.NewFailure(formstate.FailureTooLarge)
		}
		return nil, formstate.NewFailure(formstate.FailureInvalid)
	}

	return &FormData{
		Values:     values,
		Files:      files,
		StateToken: stateToken,
		HasState:   hasState,
		Meta:       meta,
		HasMeta:    hasMeta,
	}, nil
}

// parseFormTransport reads the protocol fields from a parsed request. It does
// not mutate the supplied values, allowing the HTTP boundary to retain the
// complete parse result without making it lifecycle storage.
func parseFormTransport(values url.Values) (string, bool, formstate.SubmissionMeta, bool, error) {
	limits := formstate.DefaultLimits()
	if config.Config != nil {
		limits = config.Config.FormStateLimits
	}

	stateValues, hasState := values[StateFieldName]
	if hasState {
		if len(stateValues) != 1 || stateValues[0] == "" {
			return "", true, formstate.SubmissionMeta{}, false, formstate.NewFailure(formstate.FailureInvalid)
		}
		if len(stateValues[0]) > limits.MaxEncodedTokenBytes {
			return "", true, formstate.SubmissionMeta{}, false, formstate.NewFailure(formstate.FailureTooLarge)
		}
	}

	if _, obsolete := values["_iridium_delta"]; obsolete {
		return "", hasState, formstate.SubmissionMeta{}, false, formstate.NewFailure(formstate.FailureInvalid)
	}
	metaValues, hasMeta := values[MetaFieldName]
	if hasMeta {
		if len(metaValues) != 1 || metaValues[0] == "" {
			return "", hasState, formstate.SubmissionMeta{}, true, formstate.NewFailure(formstate.FailureInvalid)
		}
		if len(metaValues[0]) > limits.MaxSubmissionMetaBytes {
			return "", hasState, formstate.SubmissionMeta{}, true, formstate.NewFailure(formstate.FailureTooLarge)
		}
		meta, err := formstate.ParseSubmissionMeta([]byte(metaValues[0]), limits)
		if err != nil {
			return "", hasState, formstate.SubmissionMeta{}, true, formstate.NewFailure(formstate.FailureInvalid)
		}
		return stateValue(stateValues), hasState, meta, true, nil
	}

	return stateValue(stateValues), hasState, formstate.SubmissionMeta{}, false, nil
}

func stateValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func cloneFormValues(values url.Values) url.Values {
	copyValues := make(url.Values, len(values))
	for key, items := range values {
		copyValues[key] = append([]string(nil), items...)
	}
	return copyValues
}

func (f *FormData) GetFieldsToValidate(additionalField ...string) []string {
	return collections.SetOf[string](additionalField...).Union(collections.SetOf[string](f.Meta.Touched...)).ToSlice()
}
