package form

import (
	context2 "github.com/asosick/iridium/core/context"
)

type TreeRootContext[T any] struct {
	context2.Context
	ContextFactory func(node *FormNode[T]) *context2.FieldContext[T]
}
