package form

import (
	"github.com/asosick/iridium/core/field"
)

type ConcreteForm[T any] struct {
	Fields []field.Field
	Route  string
}

func NewConcreteForm[T any](fields []field.Field, route string) ConcreteForm[T] {
	return ConcreteForm[T]{
		Fields: fields,
		Route:  route,
	}
}
