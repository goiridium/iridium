package pipeline

import (
	"iridium/core"
	"net/http"
)

type FormFieldHydration interface {
	fill()
	afterStateHydrated()
	afterStateUpdated()
}

type FieldContext struct {
	Set       func(target string, value interface{})
	Get       func() interface{}
	Request   *http.Request
	Model     interface{}
	operation string
}

func HydrateFormFields[Context any](fields []core.ResolvableField[Context], context *Context) {
	resolvedFields := make([]FormFieldHydration, 0)
	for _, field := range fields {
		resolvedFields = append(resolvedFields, field.Component(context))
	}
}
