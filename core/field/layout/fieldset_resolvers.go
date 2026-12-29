package layout

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterFieldSetResolvers[T core.Model]() {
	registerLayoutResolverOnce[*FieldSetResolvable[T]](func() {
		registerFieldSetResolvers[T]()
	})
}

func registerFieldSetResolvers[T core.Model]() {
	registry.RegisterContextResolver[*FieldSetResolvable[T], *FieldSetConcrete, *ctxform.Field[T]](
		resolvers.FieldSetResolver, func(ctx *ctxform.Field[T], v *FieldSetResolvable[T]) (*FieldSetConcrete, error) {
			concrete := &FieldSetConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				BorderHiddenBool: v.BorderHiddenBool.Get(ctx),
			}
			// A fieldset without a border only groups its fields: its name is
			// no heading.
			if concrete.BorderHiddenBool && !v.labelled {
				concrete.LabelStr = ""
			}
			return concrete, nil
		},
	)
}
