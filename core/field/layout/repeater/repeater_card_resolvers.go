package repeater

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterRepeaterCardResolvers[T core.Model]() {
	registerRepeaterResolverOnce[*RepeaterCardResolvable[T]](func() {
		registerRepeaterCardResolvers[T]()
	})
}

func registerRepeaterCardResolvers[T core.Model]() {
	registry.RegisterContextResolver[*RepeaterCardResolvable[T], *RepeaterCardConcrete, *ctxForm.Field[T]](
		resolvers.RepeaterCardResolver, func(ctx *ctxForm.Field[T], v *RepeaterCardResolvable[T]) (*RepeaterCardConcrete, error) {
			return &RepeaterCardConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				ReorderableBool:             v.ReorderableBool.Get(ctx),
				DeletableBool:               v.DeletableBool.Get(ctx),
				DuplicableBool:              v.DuplicableBool.Get(ctx),
				CollapsibleBool:             v.CollapsibleBool.Get(ctx),
				Index:                       v.Index,
				RepeaterNameStr:             v.RepeaterNameStr,
				ItemIDStr:                   v.ItemIDStr,
			}, nil
		},
	)
}
