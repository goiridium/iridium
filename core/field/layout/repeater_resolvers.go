package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterRepeaterResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RepeaterResolvable[T], *RepeaterConcrete, *ctxPage.FieldContext[T]](
		resolvers.RepeaterResolver, func(ctx *ctxPage.FieldContext[T], v *RepeaterResolvable[T]) (*RepeaterConcrete, error) {
			return &RepeaterConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxPage.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DuplicateableBool: v.DuplicateableBool.Get(ctx),
				DeleteableBool:    v.DeleteableBool.Get(ctx),
				CollapsableBool:   v.CollapsableBool.Get(ctx),
				ReorderableBool:   v.ReorderableBool.Get(ctx),
			}, nil
		},
	)
}
