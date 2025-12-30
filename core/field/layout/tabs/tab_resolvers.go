package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterTabResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*TabResolvable[T], *TabConcrete, *ctxPage.FieldContext[T]](
		resolvers.TabResolver, func(ctx *ctxPage.FieldContext[T], v *TabResolvable[T]) (*TabConcrete, error) {
			return &TabConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxPage.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				PrefixTextStr:  v.PrefixTextStr.Get(ctx),
				PostfixTextStr: v.PostfixTextStr.Get(ctx),
				DisabledBool:   v.DisabledBool.Get(ctx),
			}, nil
		},
	)
}
