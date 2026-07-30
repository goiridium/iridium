package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterFieldSetResolvers[T core.Model]() {
	registerLayoutResolverOnce[*FieldSetResolvable[T]](func() {
		registerFieldSetResolvers[T]()
	})
}

func registerFieldSetResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*FieldSetResolvable[T], *FieldSetConcrete, *ctxForm.Field[T]](
		resolvers.FieldSetResolver, func(ctx *ctxForm.Field[T], v *FieldSetResolvable[T]) (*FieldSetConcrete, error) {
			return &FieldSetConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				BorderHiddenBool: v.BorderHiddenBool.Get(ctx),
			}, nil
		},
	)
}
