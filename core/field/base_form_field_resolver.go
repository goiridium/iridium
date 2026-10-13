package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/tools"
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
				LiveBool:       bf.LiveBool.Get(ctx),
				LiveOnBlurBool: bf.LiveOnBlurBool.Get(ctx),
				DebounceMsInt:  debounceMs(bf.DebounceMsInt, ctx),
				SlugResolver:  bf.SlugResolver,
			}
			return bcff, nil
		},
	)
}

// debounceMs is a field's own debounce, or else the app's InputDebounceMs as
// configured when the field resolves: a field is often built (in a
// package-level variable, say) before the app sets its configuration.
func debounceMs[T core.Model](own tools.Resolvable[*ctxForm.Field[T], uint], ctx *ctxForm.Field[T]) uint {
	if own.IsSet() {
		return own.Get(ctx)
	}
	return config.Config.GetInputDebounceMs()
}
