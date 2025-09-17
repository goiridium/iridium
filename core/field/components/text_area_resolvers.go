package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterTextArea[T any]() {
	bootstrap.RegisterContextResolver[*TextAreaResolvable[T], *TextAreaConcrete, *iridiumContext.FieldContext[T]](
		resolvers.TextAreaResolver,
		func(ctx *iridiumContext.FieldContext[T], i *TextAreaResolvable[T]) (*TextAreaConcrete, error) {
			textAreaConcrete := &TextAreaConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
				Resizeable:            i.Resizeable.Get(ctx),
			}
			textAreaConcrete.AttributesMap = attributes.GenerateLiveFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return textAreaConcrete, nil
		},
	)
}
