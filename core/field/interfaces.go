package field

import (
	"net/http"

	"github.com/a-h/templ"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/files"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

// Resolvable
type IFieldResolvable[T core.Model] interface {
	GetId() string
	GetName() string
	GetFormPathNameStr() string
	IGetDefaultValue() []string
}

type IFormFieldResolvable[T core.Model] interface {
	IFormFieldHooksResolvable[T]
	ICopiableField[T]
	IFieldResolvable[T]
	GetActionable() *traits2.Actionable
	Resolve(context *context.FieldContext[T]) IFormField
	ISetFormRoute(fn func(r *http.Request) (string, error))
	ISetPrefixKey(prefix string)
	CanRunLiveCallback(context *context.FieldContext[T]) bool
}

type IFormFieldHooksResolvable[T core.Model] interface {
	GetMutateStateBeforeValidate() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	GetMutateStateBeforeFill() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error)
}

type IFormFieldLayoutResolvable[T core.Model] interface {
	IFormFieldResolvable[T]
	GetFields() []IFormFieldResolvable[T]
	GetFieldMap() map[string]IFormFieldResolvable[T]
}

// Concrete
type IField interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	SetColumnSpan(columnSpan map[string]int)
	GetDefaultValue() []string
	SetDefaultValue(defaultValue []string) *BaseFieldConcrete
	SetDisabled(disabled bool) *BaseFieldConcrete
	IsDisabled() bool
	GetLabel() string
	GetName() string
	GetId() string
	GetValue() []string
	GetFormName() string
	SetValue(value []string)
	HasFailedValidation() bool
	GetValidationMessage() string
	GetAttributes() templ.Attributes
}

type IFieldFileUpload[T core.Model] interface {
	IFormFieldResolvable[T]
	GetUploadHandler() files.FileUploadStoreHandler[T]
	GetFindFilesHandler() files.FileFindFilesHandler[T]
	GetDeleteFilesHandler() files.FileDeleteFilesHandler[T]
}

type IFieldFileUploadConcrete interface {
	IFormField
	GetUploadConfig() *files.FileUploadConfig
}

type IFormField interface {
	IField
}

type IFormLayout interface {
	IField
	GetFields() []IFormField
	GetFieldMap() map[string]IFormField
}

// Other
type ICopiableField[T core.Model] interface {
	Copy() IFormFieldResolvable[T]
}

type FormResolutionResult struct {
	Fields              []IField
	FieldsMap           map[string]IFormField
	AllValidationPassed bool
}
