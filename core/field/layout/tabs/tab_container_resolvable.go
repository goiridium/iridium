package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type TabContainerResolvable[T any] struct {
	field.BaseFormFieldLayoutResolvable[T]
	TabsArr       util.Resolvable[*context.FieldContext[T], []*TabResolvable[T]]
	DefaultTabStr util.Resolvable[*context.FieldContext[T], string]
}

func NewTabContainerResolvable[T any](name string) *TabContainerResolvable[T] {
	return &TabContainerResolvable[T]{
		BaseFormFieldLayoutResolvable: *field.NewBaseFormFieldLayoutResolvable[T](name),
		TabsArr: util.Resolvable[*context.FieldContext[T], []*TabResolvable[T]]{IsStatic: true, StaticValue: make(
			[]*TabResolvable[T], 0,
		)},
	}
}

// Local Setters

func (tcr *TabContainerResolvable[T]) Tabs(tabs ...*TabResolvable[T]) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.TabsArr, tabs)
	return tcr
}

func (tcr *TabContainerResolvable[T]) TabsFn(fn func(ctx *context.FieldContext[T]) []*TabResolvable[T]) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.TabsArr, fn)
	return tcr
}

func (tcr *TabContainerResolvable[T]) DefaultTab(tab string) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.DefaultTabStr, tab)
	return tcr
}

func (tcr *TabContainerResolvable[T]) DefaultTabFn(fn func(ctx *context.FieldContext[T]) string) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.DefaultTabStr, fn)
	return tcr
}

// Form Hooks

func (tcr *TabContainerResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	logger.Warn("implement me")
	return func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
		return state, nil
	}
}

func (tcr *TabContainerResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	logger.Warn("implement me")
	return func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
		return state, nil
	}
}

func (tcr *TabContainerResolvable[T]) GetActions() []traits.Action[T] {
	logger.Warn("implement me")
	return []traits.Action[T]{}
}

// Other

// Resolve Converts injects the current field context to resolve the concrete tab container variant
func (tr *TabContainerResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*TabContainerResolvable[T], *TabContainerConcrete, *context.FieldContext[T]](
		ctx, resolvers.TabContainerResolver, tr,
	)
}

func (tcr *TabContainerResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	// TODO - implement better copy method for the tabs themselves

	return &TabContainerResolvable[T]{
		BaseFormFieldLayoutResolvable: *tcr.BaseFormFieldLayoutResolvable.Copy(),
		TabsArr:                       tcr.TabsArr,
	}
}
