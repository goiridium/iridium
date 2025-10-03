package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type TabContainerResolvable[T any] struct {
	field.BaseFormFieldLayoutResolvable[T]
	TabsArr util.Resolvable[*context.FieldContext[T], []TabResolvable[T]]
}

func NewTabsResolvable[T any](name string) *TabContainerResolvable[T] {
	return &TabContainerResolvable[T]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

// Local Setters

func (tcr *TabContainerResolvable[T]) Tabs(tabs []TabResolvable[T]) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.TabsArr, tabs)
	return tcr
}

func (tcr *TabContainerResolvable[T]) TabsFn(fn func(ctx *context.FieldContext[T]) []TabResolvable[]) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.TabsArr, fn)
	return tcr
}

// Other

// Resolve Converts injects the current field context to resolve the concrete tab container variant
func (tr *TabContainerResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TabContainerResolvable[T], *TabContainerConcrete, *context.FieldContext[T]](
		ctx, resolvers.TabResolver, tr,
	)
}
