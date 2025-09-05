package field

import (
	"net/http"

	"github.com/a-h/templ"
)

// Resolvable
type IFieldResolvable[Context any] interface {
	GetKey() string
	Validate(context *Context) (bool, []string, string)
	IGetDefaultValue() []string
}

type IFormFieldResolvable[Context any] interface {
	IFormFieldHooksResolvable[Context]
	ICopiableField[Context]
	IFieldResolvable[Context]
	Resolve(context *Context) IFormField
	ISetFormRoute(fn func(r *http.Request) (string, error))
	ISetPrefixKey(prefix string)
}

type IFormFieldHooksResolvable[Context any] interface {
	GetAfterStateHydrated() func(state []string, ctx *Context) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *Context) ([]string, error)
	// GetAfterStateDehydrated() func(state []string, ctx *Context) ([]string, error)
}

type IFormFieldLayoutResolvable[Context any] interface {
	IFormFieldResolvable[Context]
	GetFields() []IFormFieldResolvable[Context]
}

// Concrete

type IField interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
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

type IFormField interface {
	IField
	GetDebounceRate() string
	IsLive() bool
}

// Other
type ICopiableField[Context any] interface {
	Copy() IFormFieldResolvable[Context]
}
