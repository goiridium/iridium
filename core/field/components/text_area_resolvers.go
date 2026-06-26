package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterTextArea[T core.Model]() {
	registerTextArea[T, string]()
}

func registerTextArea[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*TextAreaResolvable[T, Val]](func() {
		registerTextAreaResolver[T, Val]()
	})
}

func registerTextAreaResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*TextAreaResolvable[T, Val], *TextAreaConcrete, *ctxForm.Field[T]](
		resolvers.TextAreaResolver,
		func(ctx *ctxForm.Field[T], i *TextAreaResolvable[T, Val]) (*TextAreaConcrete, error) {
			textAreaConcrete := &TextAreaConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextAreaBlock: &bfield.TextAreaBlock{
					PlaceholderStr: i.PlaceholderStr.Get(ctx),
					ResizeableBool: i.ResizeableBool.Get(ctx),
					MaxLengthInt:   i.MaxLengthInt.Get(ctx),
					MinLengthInt:   i.MinLengthInt.Get(ctx),
					SpellCheckBool: i.SpellCheckBool.Get(ctx),
					RowsInt:        i.RowsInt.Get(ctx),
				},
			}
			textAreaConcrete.Validate(ctx, textAreaConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), textAreaConcrete.GenerateImplicitRules())

			if !textAreaConcrete.DisabledBool && !textAreaConcrete.ReadOnlyBool {
				var err error
				textAreaConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(textAreaConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return textAreaConcrete, nil
		},
	)
}
