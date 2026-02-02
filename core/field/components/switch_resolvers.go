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

func RegisterSwitch[T core.Model]() {
	registerSwitch[T, bool]()
}

func registerSwitch[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*SwitchResolvable[T, Val], *SwitchConcrete, *ctxPage.Field[T]](
		resolvers.SwitchResolver,
		func(ctx *ctxPage.Field[T], i *SwitchResolvable[T, Val]) (*SwitchConcrete, error) {
			switchConcrete := &SwitchConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				SwitchBlock: &field.SwitchBlock{
					CheckBoxBool: i.CheckBoxBool.Get(ctx),
				},
			}
			switchConcrete.FailedValidationBool, switchConcrete.ValidationMessageArr = field2.RunFieldValidation(ctx, switchConcrete.ValueArr, i.UserDefinedRules.GetRuleList(), switchConcrete.GenerateImplicitRules())
			if !switchConcrete.DisabledBool && !switchConcrete.ReadOnlyBool {
				var err error
				switchConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(switchConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return switchConcrete, nil
		},
	)
}
