package field

import (
	"net/http"

	"github.com/a-h/templ"
)

// Resolvable
type ResolvableField[Context any] interface {
	GetKey() string
	Validate(context *Context) (bool, []string, string)
	IGetDefaultValue() []string
}

type ResolvableFormField[Context any] interface {
	ResolvableFormFieldHooks[Context]
	CopiableField[Context]
	ResolvableField[Context]
	Resolve(context *Context, withValidation bool) FormField
	ISetFormRoute(fn func(r *http.Request) (string, error))
	ISetPrefixKey(prefix string)
}

type ResolvableFormFieldHooks[Context any] interface {
	GetAfterStateHydrated() func(state []string, ctx *Context) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *Context) ([]string, error)
	// GetAfterStateDehydrated() func(state []string, ctx *Context) ([]string, error)
}

type ResolvableFormFieldLayout[Context any] interface {
	ResolvableFormField[Context]
	GetFields() []ResolvableFormField[Context]
}

// Concrete

type Field interface {
	Component() templ.Component
	GetColumnSpan() map[string]int
	GetDefaultValue() []string // And this one for getting the value
	SetDefaultValue(defaultValue []string) *BaseConcreteField
	SetDisabled(disabled bool) *BaseConcreteField
	IsDisabled() bool
	GetLabel() string
	GetName() string
	GetValue() []string
	HasFailedValidation() bool
	GetValidationMessage() string
	GetAttributes() templ.Attributes
}

type FormField interface {
	Field
	GetDebounceRate() string
	IsLive() bool
}

// Other
type CopiableField[Context any] interface {
	Copy() ResolvableFormField[Context]
}
