package tabs

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterTabResolvers[T core.Model]() {
	registerTabResolverOnce[*TabResolvable[T]](func() {
		registerTabResolvers[T]()
	})
}

func registerTabResolvers[T core.Model]() {
	registry.RegisterContextResolver[*TabResolvable[T], *TabConcrete, *ctxform.Field[T]](
		resolvers.TabResolver, func(ctx *ctxform.Field[T], v *TabResolvable[T]) (*TabConcrete, error) {
			layout := registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
				ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
			)
			// A tab's id is its key in the container (DefaultTab, data-tab-id),
			// no element's: those are the container's, with the form's prefix.
			layout.IDStr = v.IDStr
			return &TabConcrete{
				BaseFormFieldLayoutConcrete: layout,
				PrefixIconObj:               v.PrefixIconObj.Get(ctx),
				PostfixIconObj:              v.PostfixIconObj.Get(ctx),
				PrefixTextStr:               v.PrefixTextStr.Get(ctx),
				PostfixTextStr:              v.PostfixTextStr.Get(ctx),
				ShortcutObj:                 v.ShortcutObj.Get(ctx),
			}, nil
		},
	)
}
