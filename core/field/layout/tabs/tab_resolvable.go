package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type TabResolvable[T any] struct {
	TitleStr   util.Resolvable[*context.FieldContext[T], string]
	ContentArr util.Resolvable[*context.FieldContext[T], []field.IFormField]
}

func NewTabResolvable[T any](name string) *TabResolvable[T] {
	return &TabResolvable[T]{
		TitleStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: name, IsStatic: true},
		ContentArr: util.Resolvable[*context.FieldContext[T], []field.IFormField]{StaticValue: make(
			[]field.IFormField, 0,
		), IsStatic: true},
	}
}

// Local Setters

// Title sets the title of the current tab
func (tr *TabResolvable[T]) Title(title string) *TabResolvable[T] {
	util.SetFieldValue(&tr.TitleStr, title)
	return tr
}

// TitleFn is a callback alias for the Title method
func (tr *TabResolvable[T]) TitleFn(title func(ctx *context.FieldContext[T]) string) *TabResolvable[T] {
	util.SetFieldValue(&tr.TitleStr, title)
	return tr
}

// Content sets the fields to be rendered in the tab
func (tr *TabResolvable[T]) Content(content ...field.IFormField) *TabResolvable[T] {
	util.SetFieldValue(&tr.ContentArr, content)
	return tr
}

// ContentFn is a callback alias for the Content method
func (tr *TabResolvable[T]) ContentFn(content func(ctx *context.FieldContext[T]) []field.IFormField) *TabResolvable[T] {
	util.SetFieldValue(&tr.ContentArr, content)
	return tr
}

// Other

// Resolve resolves the current tab to it's concrete representation based on the current request context
func (tr *TabResolvable[T]) Resolve(ctx *context.FieldContext[T]) *TabConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TabResolvable[T], *TabConcrete, *context.FieldContext[T]](
		ctx, resolvers.TabResolver, tr,
	)
}
