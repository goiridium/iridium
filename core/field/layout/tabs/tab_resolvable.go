package tabs

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/util"
)

type TabResolvable[T any] struct {
	KeyStr         string
	TitleStr       util.Resolvable[*context.FieldContext[T], string]
	SchemaArr      util.Resolvable[*context.FieldContext[T], []field.IFormFieldResolvable[T]]
	AttributesMap  util.Resolvable[*context.FieldContext[T], map[string]any]
	PrefixIconObj  util.Resolvable[*context.FieldContext[T], *icon.Icon]
	PostfixIconObj util.Resolvable[*context.FieldContext[T], *icon.Icon]
	PrefixTextStr  util.Resolvable[*context.FieldContext[T], string]
	PostfixTextStr util.Resolvable[*context.FieldContext[T], string]
	DisabledBool   util.Resolvable[*context.FieldContext[T], bool]
}

func NewTabResolvable[T any](name string) *TabResolvable[T] {
	return &TabResolvable[T]{
		KeyStr:   name,
		TitleStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: name, IsStatic: true},
		SchemaArr: util.Resolvable[*context.FieldContext[T], []field.IFormFieldResolvable[T]]{StaticValue: make(
			[]field.IFormFieldResolvable[T], 0,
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

// Schema sets the fields to be rendered in the tab
func (tr *TabResolvable[T]) Schema(content ...field.IFormFieldResolvable[T]) *TabResolvable[T] {
	util.SetFieldValue(&tr.SchemaArr, content)
	return tr
}

// SchemaFn is a callback alias for the Schema method
func (tr *TabResolvable[T]) SchemaFn(content func(ctx *context.FieldContext[T]) []field.IFormFieldResolvable[T]) *TabResolvable[T] {
	util.SetFieldValue(&tr.SchemaArr, content)
	return tr
}

func (tr *TabResolvable[T]) Attributes(attributes map[string]any) *TabResolvable[T] {
	util.SetFieldValue(&tr.AttributesMap, attributes)
	return tr
}

func (tr *TabResolvable[T]) AttributesFn(fn func(ctx *context.FieldContext[T]) map[string]any) *TabResolvable[T] {
	util.SetFieldValue(&tr.AttributesMap, fn)
	return tr
}

func (tr *TabResolvable[T]) PrefixIcon(icon *icon.Icon) *TabResolvable[T] {
	util.SetFieldValue(&tr.PrefixIconObj, icon)
	return tr
}

func (tr *TabResolvable[T]) PrefixIconFn(icon func(ctx *context.FieldContext[T]) *icon.Icon) *TabResolvable[T] {
	util.SetFieldValue(&tr.PrefixIconObj, icon)
	return tr
}

func (tr *TabResolvable[T]) PostfixIcon(icon *icon.Icon) *TabResolvable[T] {
	util.SetFieldValue(&tr.PostfixIconObj, icon)
	return tr
}

func (tr *TabResolvable[T]) PostfixIconFn(icon func(ctx *context.FieldContext[T]) *icon.Icon) *TabResolvable[T] {
	util.SetFieldValue(&tr.PostfixIconObj, icon)
	return tr
}

func (tr *TabResolvable[T]) PrefixText(text string) *TabResolvable[T] {
	util.SetFieldValue(&tr.PrefixTextStr, text)
	return tr
}

func (tr *TabResolvable[T]) PrefixTextFn(text func(ctx *context.FieldContext[T]) string) *TabResolvable[T] {
	util.SetFieldValue(&tr.PrefixTextStr, text)
	return tr
}

func (tr *TabResolvable[T]) PostfixText(text string) *TabResolvable[T] {
	util.SetFieldValue(&tr.PostfixTextStr, text)
	return tr
}

func (tr *TabResolvable[T]) PostfixTextFn(text func(ctx *context.FieldContext[T]) string) *TabResolvable[T] {
	util.SetFieldValue(&tr.PostfixTextStr, text)
	return tr
}

func (tr *TabResolvable[T]) Disabled() *TabResolvable[T] {
	util.SetFieldValue(&tr.DisabledBool, true)
	return tr
}

func (tr *TabResolvable[T]) DisabledFn(disabled func(ctx *context.FieldContext[T]) bool) *TabResolvable[T] {
	util.SetFieldValue(&tr.DisabledBool, disabled)
	return tr
}

// Other

// Resolve resolves the current tab to it's concrete representation based on the current request context
func (tr *TabResolvable[T]) Resolve(ctx *context.FieldContext[T]) *TabConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TabResolvable[T], *TabConcrete, *context.FieldContext[T]](
		ctx, resolvers.TabResolver, tr,
	)
}
