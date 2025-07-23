package layout

import "iridium/core"

type ConcreteForm[T any] struct {
	Fields []core.Field
	Route  string
}

func NewConcreteForm[T any](fields []core.Field, route string) ConcreteForm[T] {
	return ConcreteForm[T]{
		Fields: fields,
		Route:  route,
	}
}
