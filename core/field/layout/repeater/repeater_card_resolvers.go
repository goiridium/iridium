package repeater

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func RegisterRepeaterCardResolvers[T core.Model]() {
	registerRepeaterResolverOnce[*RepeaterCardResolvable[T]](func() {
		registerRepeaterCardResolvers[T]()
	})
}

func registerRepeaterCardResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RepeaterCardResolvable[T], *RepeaterCardConcrete, *ctxForm.Field[T]](
		resolvers.RepeaterCardResolver, func(ctx *ctxForm.Field[T], v *RepeaterCardResolvable[T]) (*RepeaterCardConcrete, error) {
			return &RepeaterCardConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				ReorderableBool:             v.ReorderableBool.Get(ctx),
				DeleteableBool:              v.DeleteableBool.Get(ctx),
				DuplicateableBool:           v.DuplicateableBool.Get(ctx),
				CollapsableBool:             v.CollapsableBool.Get(ctx),
				Index:                       v.Index,
				RepeaterNameStr:             v.RepeaterNameStr,
			}, nil
		},
	)
}
