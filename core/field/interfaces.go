package field

import (
	"net/http"

	"github.com/a-h/templ"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/files"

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
	GetUploadHandler() files.FileUploadStoreHandler[T]
	GetFindFilesHandler() files.FileFindFilesHandler[T]
	GetDeleteFilesHandler() files.FileDeleteFilesHandler[T]
	GetFileUploadConfig(ctx *context.FormSubmitContext[T]) (*files.FileUploadConfig, error)
}

type IFieldFileUploadConcrete interface {
	IFormField
	GetUploadConfig() *files.FileUploadConfig
}

type IFormField interface {
	IField
	// GetDebounceRate() string
	// IsLive() bool
}

type IFormLayout interface {
	IField
	GetFields() []IFormField
	GetFieldMap() map[string]IFormField
}

// Other
type ICopiableField[T any] interface {
	Copy() IFormFieldResolvable[T]
}

type FormResolutionResult struct {
	Fields              []IField
	FieldsMap           map[string]IFormField
	AllValidationPassed bool
}
