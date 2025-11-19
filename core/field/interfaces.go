package field

import (
	"mime/multipart"
	"net/http"

	"github.com/a-h/templ"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"

	"github.com/iridiumgo/iridium/core/context"
)

// Resolvable
type IFieldResolvable[T any] interface {
	GetId() string
	GetName() string
	GetFormPathNameStr() string
	IGetDefaultValue() []string
}

type IFormFieldResolvable[T any] interface {
	IFormFieldHooksResolvable[T]
	ICopiableField[T]
	IFieldResolvable[T]
	GetActionable() *traits2.Actionable
	Resolve(context *context.FieldContext[T]) IFormField
	ISetFormRoute(fn func(r *http.Request) (string, error))
	ISetPrefixKey(prefix string)
	CanRunLiveCallback(context *context.FieldContext[T]) bool
}

type IFormFieldHooksResolvable[T any] interface {
	GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	// GetAfterStateDehydrated() func(state []string, ctx *Context) ([]string, error)
}

type IFormFieldLayoutResolvable[T any] interface {
	IFormFieldResolvable[T]
	GetFields() []IFormFieldResolvable[T]
	GetFieldMap() map[string]IFormFieldResolvable[T]
}

// Concrete
type IField interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
	GetDefaultValue() []string // And this one for getting the value
	SetDefaultValue(defaultValue []string) *BaseFieldConcrete
	SetDisabled(disabled bool) *BaseFieldConcrete
	IsDisabled() bool
	GetLabel() string
	GetName() string
	GetValue() []string
	HasFailedValidation() bool
	GetValidationMessage() string
	GetAttributes() templ.Attributes
}

type IFieldFileUpload[T any] interface {
	IFormFieldResolvable[T]
	GetUploadHandler() FileUploadStoreHandler[T]
	GetFindFilesHandler() FileFindFilesHandler[T]
	GetDeleteFilesHandler() FileDeleteFilesHandler[T]
}

type IFormField interface {
	IField
	// GetDebounceRate() string
	// IsLive() bool
}

// Other
type ICopiableField[T any] interface {
	Copy() IFormFieldResolvable[T]
}

type FormResolutionResult struct {
	Fields              []IField
	AllValidationPassed bool
}

// Types
type IFileUploadFile interface {
	GetId() string
	GetName() string
	GetSize() int64
	GetType() string
	GetURL() string
}
type FileUploadFile struct {
	ID   string `json:"id"`   // Unique DB ID or path
	Name string `json:"name"` // Display name (e.g. "report.pdf")
	Size int64  `json:"size"` // In bytes
	Type string `json:"type"` // Mime type (optional, for icons)
	URL  string `json:"url"`  // URL to view/download (optional)
}

func (f *FileUploadFile) GetId() string {
	return f.ID
}
func (f *FileUploadFile) GetName() string {
	return f.Name
}
func (f *FileUploadFile) GetSize() int64 {
	return f.Size
}
func (f *FileUploadFile) GetType() string {
	return f.Type
}
func (f *FileUploadFile) GetURL() string {
	return f.URL
}

type FileUploadStoreHandler[T any] func(ctx *context.FormSubmitContext[T], fh []*multipart.FileHeader) error
type FileFindFilesHandler[T any] func(ctx *context.FieldContext[T]) ([]IFileUploadFile, error)
type FileDeleteFilesHandler[T any] func(ctx *context.FormSubmitContext[T], paths []string) error
