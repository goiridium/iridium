package field

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterBaseFormField[T core.Model]() {
	registerFieldResolverOnce[*BaseFormFieldResolvable[T]](func() {
		registerBaseFormField[T]()
	})
}

func registerBaseFormField[T core.Model]() {
	registry.RegisterContextResolver[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxform.Field[T]](
		resolvers.BaseFormFieldResolver,
		func(ctx *ctxform.Field[T], bf *BaseFormFieldResolvable[T]) (*BaseFormFieldConcrete, error) {
			base := registry.MustResolveConcreteWithContext[*BaseFieldResolvable[T], *BaseFieldConcrete, *ctxform.Field[T]](
				ctx, resolvers.BaseFieldResolver, bf.BaseFieldResolvable,
			)
			return resolveBaseFormField(ctx, base, bf.FieldNode(), &bf.formFieldOptions), nil
		},
	)
}

func resolveBaseFormField[C ctxbase.CustomContext](ctx C, base *BaseFieldConcrete, node *FieldNode, o *formFieldOptions[C]) *BaseFormFieldConcrete {
	return &BaseFormFieldConcrete{
		BaseFieldConcrete: base,
		LiveBool:          o.LiveBool.Get(ctx),
		LiveOnBlurBool:    o.LiveOnBlurBool.Get(ctx),
		DebounceMsInt:     debounceMs(o.DebounceMsInt, ctx),
		SlugResolver:      node.SlugResolver,
	}
}

// debounceMs is a field's own debounce, or else the app's InputDebounceMs as
// configured when the field resolves: a field is often built (in a
// package-level variable, say) before the app sets its configuration.
func debounceMs[C ctxbase.CustomContext](own tools.Resolvable[C, uint], ctx C) uint {
	if own.IsSet() {
		return own.Get(ctx)
	}
	return config.Config.GetInputDebounceMs()
}
