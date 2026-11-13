package tabs

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterTabResolvers[T core.Model]() {
	registerTabResolverOnce[*TabResolvable[T]](func() {
		registerTabResolvers[T]()
	})
}

func registerTabResolvers[T core.Model]() {
	registry.RegisterContextResolver[*TabResolvable[T], *TabConcrete, *ctxForm.Field[T]](
		resolvers.TabResolver, func(ctx *ctxForm.Field[T], v *TabResolvable[T]) (*TabConcrete, error) {
			return &TabConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				PrefixTextStr:  v.PrefixTextStr.Get(ctx),
				PostfixTextStr: v.PostfixTextStr.Get(ctx),
				ShortcutObj:    v.ShortcutObj.Get(ctx),
			}, nil
		},
	)
}
