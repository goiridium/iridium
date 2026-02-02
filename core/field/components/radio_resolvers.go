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

func RegisterRadio[T core.Model]() {
	registerRadio[T, string]()
}

func registerRadio[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T, Val], *RadioConcrete, *ctxPage.Field[T]](
		resolvers.RadioResolver,
		func(ctx *ctxPage.Field[T], i *RadioResolvable[T, Val]) (*RadioConcrete, error) {
			radioConcrete := &RadioConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RadioBlock: &field.RadioBlock{
					OptionsMap:          i.OptionsArr.Get(ctx),
					OptionAttributesMap: i.OptionAttributes.Get(ctx),
					DescriptionsMap:     i.DescriptionsArr.Get(ctx),
					GroupedBool:         i.GroupedBool.Get(ctx),
				},
			}
			radioConcrete.FailedValidationBool, radioConcrete.ValidationMessageArr = field2.RunFieldValidation(ctx, radioConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), radioConcrete.GenerateImplicitRules())

			if !radioConcrete.DisabledBool && !radioConcrete.ReadOnlyBool {
				var err error
				radioConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(radioConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return radioConcrete, nil
		},
	)

}
