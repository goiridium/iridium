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

func registerInput[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*InputResolvable[T, Val]](func() {
		registerInputResolver[T, Val]()
	})
}

func registerInputResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver(
		resolvers.InputResolver,
		func(ctx *ctxForm.Field[T], i *InputResolvable[T, Val]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				TextInputBlock: &bfield.TextInputBlock{
					TypeStr:            i.TypeStr.Get(ctx),
					ModeStr:            i.ModeStr.Get(ctx),
					NumericStepFlt:     i.NumericStepFlt.Get(ctx),
					AutocompleteBool:   i.AutocompleteBool.Get(ctx),
					VisualPasswordBool: i.VisualPasswordBool.Get(ctx),
					ClearableBool:      i.ClearableBool.Get(ctx),
					PlaceholderStr:     i.PlaceholderStr.Get(ctx),
					PrefixIconObj:      i.PrefixIconObj.Get(ctx),
					PostfixIconObj:     i.PostfixIconObj.Get(ctx),
					MaxValueFlt:        i.MaxValueFlt.Get(ctx),
					MinValueFlt:        i.MinValueFlt.Get(ctx),
					MaxValueSetBool:    i.MaxValueSetBool,
					MinValueSetBool:    i.MinValueSetBool,
					MaxLengthInt:       i.MaxLengthInt.Get(ctx),
					MinLengthInt:       i.MinLengthInt.Get(ctx),
					PatternStr:         i.PatternStr.Get(ctx),
				},
				IntegerBool: i.integerBool,
			}
			if i.patternRule != nil {
				inputConcrete.PatternRule = i.patternRule
			}
			inputConcrete.Validate(ctx, inputConcrete.ValueArr, i.UserDefinedRules.GetRules(), inputConcrete.GenerateImplicitRules())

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
