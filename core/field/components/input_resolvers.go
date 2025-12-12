package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterInput[T core.Model]() {
	bootstrap.RegisterContextResolver[*InputResolvable[T], *InputConcrete, *iridiumContext.FieldContext[T]](
		resolvers.InputResolver,
		func(ctx *iridiumContext.FieldContext[T], i *InputResolvable[T]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextInputBlock: &field.TextInputBlock{
					DescriptionStr:   i.DescriptionStr.Get(ctx),
					InlineBool:       i.InlineBool.Get(ctx),
					PostfixIconObj:   i.PostfixIconObj.Get(ctx),
					PrefixIconObj:    i.PrefixIconObj.Get(ctx),
					TypeStr:          i.TypeStr.Get(ctx),
					ModeStr:          i.ModeStr.Get(ctx),
					AutoCompleteBool: i.AutoCompleteBool.Get(ctx),
					NumericStepInt:   i.NumericStepInt.Get(ctx),
				},
			}
			var err error
			inputConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(inputConcrete.BaseFormFieldConcrete, ctx)
			if err != nil {
				return nil, err
			}
			return inputConcrete, nil
		},
	)
}
