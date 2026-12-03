package repeater

import (
	"errors"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/routes"
)

func RegisterKeyValueResolvers[T core.Model]() {
	registerRepeaterResolverOnce[*KeyValueResolvable[T]](func() {
		registerKeyValueResolvers[T]()
	})
}

func registerKeyValueResolvers[T core.Model]() {
	registry.RegisterContextResolver[*KeyValueResolvable[T], *KeyValueConcrete, *ctxform.Field[T]](
		resolvers.KeyValueResolver, func(ctx *ctxform.Field[T], v *KeyValueResolvable[T]) (*KeyValueConcrete, error) {
			if v.SlugResolver == nil {
				return nil, errors.New("key-value field: SlugResolver was never set; was this field added to a form?")
			}
			route, err := v.SlugResolver(ctx)
			if err != nil {
				return nil, err
			}
			return &KeyValueConcrete{
				RepeaterConcrete: &RepeaterConcrete{
					BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
					DeletableBool:               v.DeletableBool.Get(ctx),
					ReorderableBool:             v.ReorderableBool.Get(ctx),
					MinCount:                    v.MinRowCount.Get(&ctx.FormSubmit),
					MaxCount:                    v.MaxRowCount.Get(&ctx.FormSubmit),
					LiveRoute:                   ctx.PanelPath() + route + routes.FormLiveRoute,
				},
				KeyLabelStr:   v.KeyLabelStr.Get(ctx),
				ValueLabelStr: v.ValueLabelStr.Get(ctx),
				AddLabelStr:   v.AddLabelStr.Get(ctx),
			}, nil
		},
	)
	RegisterRepeaterCardResolvers[T]()
}
