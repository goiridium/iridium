package field

import (
	"github.com/a-h/templ"
)

type ResolvableFieldLayout[Context any] interface {
	GetFields() []ResolvableFormField[Context]
}

type FieldLayout interface {
	GetFields() []Field
	GetColumns() map[string]int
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
	Component(context *Context) templ.Component
	IGetDefaultValue() []string
}

type ResolvableFormField[Context any] interface {
	ResolvableField[Context]
	Resolve(context *Context, withValidation bool) FormField
	GetAfterStateHydrated() func(ctx *Context) []string
	ISetFormRoute(route string)
}
