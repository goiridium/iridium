package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterBaseFormField[T core.Model]() {

	bootstrap.RegisterContextResolver[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxPage.FieldContext[T]](
		resolvers.BaseFormFieldResolver,
		func(ctx *ctxPage.FieldContext[T], bf *BaseFormFieldResolvable[T]) (*BaseFormFieldConcrete, error) {
			bcff := &BaseFormFieldConcrete{
				BaseFieldConcrete: bootstrap.MustResolveConcreteWithContext[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxPage.FieldContext[T]](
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
