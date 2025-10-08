package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TextColumnInstance[T any] struct {
	TextColumnConcrete[T]
	ValueStr string
}

func NewTextColumnInstance[T any](value string, columnDef *TextColumnConcrete[T]) *TextColumnInstance[T] {
	return &TextColumnInstance[T]{
		TextColumnConcrete: *columnDef,
		ValueStr:           value,
	}
}

func (t *TextColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextColumn, t)
}
