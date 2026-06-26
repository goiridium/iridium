package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func RegisterBaseFormField[T core.Model]() {
	registerFieldResolverOnce[*BaseFormFieldResolvable[T]](func() {
		registerBaseFormField[T]()
	})
}

func registerBaseFormField[T core.Model]() {
	bootstrap.RegisterContextResolver[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxForm.Field[T]](
		resolvers.BaseFormFieldResolver,
		func(ctx *ctxForm.Field[T], bf *BaseFormFieldResolvable[T]) (*BaseFormFieldConcrete, error) {
			bcff := &BaseFormFieldConcrete{
				BaseFieldConcrete: bootstrap.MustResolveConcreteWithContext[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFieldResolver, bf.BaseFieldResolvable,
				),
				LiveBool:      bf.LiveBool.Get(ctx),
				DebounceMsInt: bf.DebounceMsInt.Get(ctx),
				SlugResolver:  bf.SlugResolver,
			}
			return bcff, nil
		},
	)
}
