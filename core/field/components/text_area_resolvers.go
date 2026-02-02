package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterTextArea[T core.Model]() {
	registerTextArea[T, string]()
}

func registerTextArea[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*TextAreaResolvable[T, Val], *TextAreaConcrete, *ctxPage.Field[T]](
		resolvers.TextAreaResolver,
		func(ctx *ctxPage.Field[T], i *TextAreaResolvable[T, Val]) (*TextAreaConcrete, error) {
			textAreaConcrete := &TextAreaConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextAreaBlock: &field.TextAreaBlock{
					PlaceholderStr: i.PlaceholderStr.Get(ctx),
					ResizeableBool: i.ResizeableBool.Get(ctx),
					MaxLengthInt:   i.MaxLengthInt.Get(ctx),
					MinLengthInt:   i.MinLengthInt.Get(ctx),
					SpellCheckBool: i.SpellCheckBool.Get(ctx),
				},
			}
			textAreaConcrete.FailedValidationBool, textAreaConcrete.ValidationMessageArr = field2.RunFieldValidation(ctx, textAreaConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), textAreaConcrete.GenerateImplicitRules())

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
