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

func RegisterInput[T core.Model]() {
	registerInput[T, string]()
	registerInput[T, int]()
	registerInput[T, float64]()
	registerInput[T, float32]()
	registerInput[T, bool]()
	registerInput[T, []string]()
}

func registerInput[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*InputResolvable[T, Val], *InputConcrete, *ctxPage.Field[T]](
		resolvers.InputResolver,
		func(ctx *ctxPage.Field[T], i *InputResolvable[T, Val]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextInputBlock: &field.TextInputBlock{
					TypeStr:          i.TypeStr.Get(ctx),
					ModeStr:          i.ModeStr.Get(ctx),
					DescriptionStr:   i.DescriptionStr.Get(ctx),
					NumericStepFlt:   i.NumericStepFlt.Get(ctx),
					AutoCompleteBool: i.AutoCompleteBool.Get(ctx),
					PlaceholderStr:   i.PlaceholderStr.Get(ctx),
					PrefixIconObj:    i.PrefixIconObj.Get(ctx),
					PostfixIconObj:   i.PostfixIconObj.Get(ctx),
					MaxValueFlt:      i.MaxValueFlt.Get(ctx),
					MinValueFlt:      i.MinValueFlt.Get(ctx),
					MaxLengthInt:     i.MaxLengthInt.Get(ctx),
					MinLengthInt:     i.MinLengthInt.Get(ctx),
				},
			}
			inputConcrete.FailedValidationBool, inputConcrete.ValidationMessageArr = field2.RunFieldValidation(ctx, inputConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), inputConcrete.GenerateImplicitRules())

			if !inputConcrete.DisabledBool && !inputConcrete.ReadOnlyBool {
				var err error
				inputConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(inputConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return inputConcrete, nil
		},
	)
}
