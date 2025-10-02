package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
)

type TabContainerResolvable[T any] struct {
	field.BaseFormFieldLayoutResolvable[T]
	Tabs []TabResolvable
}

func NewTabsResolvable[T any](name string) *TabContainerResolvable[T] {
	return &TabContainerResolvable[T]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

// Other

// Resolve Converts injects the current field context to resolve the concrete tab container variant
func (tr *TabContainerResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TabContainerResolvable[T], *TabConcrete, *context.FieldContext[T]](
		ctx, resolvers.TabResolver, tr,
	)
}
