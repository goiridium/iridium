package components

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/types"
)

func RegisterRadio[T core.Model]() {
	registerRadio[T, string]()
}

func registerRadio[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*RadioResolvable[T, Val]](func() {
		registerRadioResolver[T, Val]()
	})
}

func registerRadioResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T, Val], *RadioConcrete, *ctxForm.Field[T]](
		resolvers.RadioResolver,
		func(ctx *ctxForm.Field[T], i *RadioResolvable[T, Val]) (*RadioConcrete, error) {
			return resolveRadio(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.RadioBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)

}

func resolveRadio[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.RadioBlockResolvable[C], rules []rules.IRule) (*RadioConcrete, error) {
	radioConcrete := &RadioConcrete{
		BaseFormFieldConcrete: base,
		RadioBlock: &bfield.RadioBlock{
			OptionsMap:          collections.OrEmpty(block.OptionsArr.Get(ctx)),
			OptionAttributesMap: block.OptionAttributes.Get(ctx),
			DescriptionsMap:     block.DescriptionsArr.Get(ctx),
			GroupedBool:         block.GroupedBool.Get(ctx),
			MultipleBool:        block.MultipleBool.Get(ctx),
		},
	}
	radioConcrete.Validate(ctx, radioConcrete.ValueArr, rules, radioConcrete.GenerateImplicitRules())

	if !radioConcrete.DisabledBool && !radioConcrete.ReadOnlyBool {
		var err error
		radioConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(radioConcrete.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return radioConcrete, nil
}
