package form

import (
	"github.com/asosick/iridium/core/form"
)

type ConcreteForm[T any] struct {
	form.FormInstance[T]
}

func NewConcreteForm[T any](form form.FormInstance[T]) ConcreteForm[T] {
	return ConcreteForm[T]{
		FormInstance: form,
	}
}
