package field

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/core/context"
)

// Resolvable
type IFieldResolvable[Context context.CustomContext] interface {
	GetKey() string
	IGetDefaultValue() []string
}

type IFormFieldResolvable[Context context.CustomContext] interface {
	IFormFieldHooksResolvable[Context]
	ICopiableField[Context]
	IFieldResolvable[Context]
	Resolve(context Context) IFormField
	ISetFormRoute(fn func(r *http.Request) (string, error))
	ISetPrefixKey(prefix string)
}

type IFormFieldHooksResolvable[Context context.CustomContext] interface {
	GetAfterStateHydrated() func(state []string, ctx Context) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx Context) ([]string, error)
	// GetAfterStateDehydrated() func(state []string, ctx *Context) ([]string, error)
}

type IFormFieldLayoutResolvable[Context context.CustomContext] interface {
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
type ICopiableField[Context context.CustomContext] interface {
	Copy() IFormFieldResolvable[Context]
}
