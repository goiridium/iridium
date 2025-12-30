package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterSwitch[T core.Model]() {
	bootstrap.RegisterContextResolver[*SwitchResolvable[T], *SwitchConcrete, *ctxPage.FieldContext[T]](
		resolvers.SwitchResolver,
		func(ctx *ctxPage.FieldContext[T], i *SwitchResolvable[T]) (*SwitchConcrete, error) {
			switchConcrete := &SwitchConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				SwitchBlock: &field.SwitchBlock{
					CheckBoxBool: i.CheckBoxBool.Get(ctx),
				},
			}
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
