package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterTextArea[T core.Model]() {
	bootstrap.RegisterContextResolver[*TextAreaResolvable[T], *TextAreaConcrete, *iridiumContext.FieldContext[T]](
		resolvers.TextAreaResolver,
		func(ctx *iridiumContext.FieldContext[T], i *TextAreaResolvable[T]) (*TextAreaConcrete, error) {
			textAreaConcrete := &TextAreaConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				PlaceholderStr:        i.PlaceholderStr.Get(ctx),
				ResizeableBool:        i.ResizeableBool.Get(ctx),
				MaxLengthInt:          i.MaxLengthInt.Get(ctx),
				MinLengthInt:          i.MinLengthInt.Get(ctx),
				SpellCheckBool:        i.SpellCheckBool.Get(ctx),
			}
			var err error
			textAreaConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(textAreaConcrete.BaseFormFieldConcrete, ctx)
			if err != nil {
				return nil, err
			}
			return textAreaConcrete, nil
		},
	)
}
