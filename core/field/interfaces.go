package field

import (
	"github.com/a-h/templ"
	"net/http"
)

type ResolvableFieldLayout[Context any] interface {
	GetFields() []ResolvableFormField[Context]
}

type FieldLayout interface {
	GetFields() []Field
	GetColumns() map[string]int
}

type CopiableField[Context any] interface {
	Copy() ResolvableFormField[Context]
}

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

type ResolvableField[Context any] interface {
	GetKey() string
	Validate(context *Context) (bool, []string, string)
	//Resolve(context *Context, withValidation bool) Field
	//Component(context *Context) templ.Component
	IGetDefaultValue() []string
}

type ResolvableFormFieldHooks[Context any] interface {
	GetAfterStateHydrated() func(state []string, ctx *Context) ([]string, error)
	GetAfterStateUpdated() func(state []string, ctx *Context) ([]string, error)
	//GetAfterStateDehydrated() func(state []string, ctx *Context) ([]string, error)
}

type ResolvableFormField[Context any] interface {
	ResolvableFormFieldHooks[Context]
	CopiableField[Context]
	ResolvableField[Context]
	Resolve(context *Context, withValidation bool) FormField
	GetAfterStateHydrated() func(state []string, ctx *Context) ([]string, error)
	ISetFormRoute(fn func(r *http.Request) (string, error))

	// LiveBool update hooks
	//AfterStateUpdated(state []string, ctx *Context) ([]string, error)
	//
	//// Validation preparation hooks
	////MutateStateForValidation(state []string, ctx *context.FieldContext[T]) ([]string, error)
	////BeforeStateDehydrated(state []string, ctx *context.FieldContext[T]) ([]string, error)
	//
	//// Dehydration hooks
	////DehydrateStateForValidation(state []string, ctx *context.FieldContext[T]) ([]string, error)
	//AfterStateDehydrated(state []string, ctx *Context) ([]string, error)
}
