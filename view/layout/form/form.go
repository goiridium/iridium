package form

import (
	"github.com/asosick/iridium/core/field"
)

type ConcreteForm[T any] struct {
	Fields        []field.Field
	SubmitVisible bool
	Route         string
}

func NewConcreteForm[T any](fields []field.Field, route string, submitVisible bool) ConcreteForm[T] {
	return ConcreteForm[T]{
		Fields:        fields,
		Route:         route,
		SubmitVisible: submitVisible,
	}
}
