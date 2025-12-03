package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
)

func RegisterBaseFormField[T core.Model]() {

	bootstrap.RegisterContextResolver[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
		resolvers.BaseFormFieldResolver,
		func(ctx *iridiumContext.FieldContext[T], bf *BaseFormFieldResolvable[T]) (*BaseFormFieldConcrete, error) {
			bcff := &BaseFormFieldConcrete{
				BaseFieldConcrete: bootstrap.MustResolveConcreteWithContext[*BaseFieldResolvable[T], *BaseFieldConcrete, *iridiumContext.FieldContext[T]](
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
