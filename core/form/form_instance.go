package form

import "github.com/asosick/iridium/core/field"

type FormInstance[T any] struct {
	ConcreteForm  *ConcreteForm[T]
	Fields        []field.Field
	SubmitRoute   string
	SubmitVisible bool
}
