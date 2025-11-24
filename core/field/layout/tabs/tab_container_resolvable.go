package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type TabContainerResolvable[T any] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	TabsArr       []*TabResolvable[T]
	DefaultTabStr util.Resolvable[*context.FieldContext[T], string]
	AsideBool     util.Resolvable[*context.FieldContext[T], bool]
}

func NewTabContainerResolvable[T any](name string) *TabContainerResolvable[T] {
	return &TabContainerResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		TabsArr:                       make([]*TabResolvable[T], 0),
	}
}

// Local Setters
make the tabs also be layouts!
func (tcr *TabContainerResolvable[T]) Tabs(tabs ...*TabResolvable[T]) *TabContainerResolvable[T] {
	tcr.TabsArr = tabs
	for _, t := range tabs {
		t.SetNestedFieldPrefixes(tcr.Name)
		tcr.SchemaArr = append(tcr.SchemaArr, t.SchemaArr...)
		tcr.SchemaMap = util.MergeMaps(tcr.SchemaMap, t.SchemaMap)
	}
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

func (tcr *TabContainerResolvable[T]) Aside() *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.AsideBool, true)
	return tcr
}

func (tcr *TabContainerResolvable[T]) AsideFn(value func(ctx *context.FieldContext[T]) bool) *TabContainerResolvable[T] {
	util.SetFieldValue(&tcr.AsideBool, value)
	return tcr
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
		BaseFormFieldLayoutResolvable: tcr.BaseFormFieldLayoutResolvable.Copy(),
		TabsArr:                       tcr.TabsArr,
		AsideBool:                     tcr.AsideBool,
	}
}
