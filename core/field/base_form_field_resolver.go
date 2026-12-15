package field

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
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
	// The field's rules run on ctx once the field resolves: give them the
	// field's own wording for their messages. Setting nil keeps the messages
	// of a field that resolved on ctx before from reaching one that has none.
	messages := validationMessages(ctx, o.ValidationMessagesMap.Get(ctx), o.ValidationMessagesMap.IsStatic)
	if setter, ok := any(ctx).(interface{ SetValidationMessages(map[string]string) }); ok {
		setter.SetValidationMessages(messages)
	}
	return &BaseFormFieldConcrete{
		BaseFieldConcrete: base,
		LiveBool:          o.LiveBool.Get(ctx),
		LiveOnBlurBool:    o.LiveOnBlurBool.Get(ctx),
		DebounceMsInt:     debounceMs(o.DebounceMsInt, ctx),
		SlugResolver:      node.SlugResolver,

		ValidationMessagesMap: messages,
	}
}

// debounceMs is a field's own debounce, or else the InputDebounceMs of the
// app whose request resolves the field.
func debounceMs[C ctxbase.CustomContext](own tools.Resolvable[C, uint], ctx C) uint {
	if own.IsSet() {
		return own.Get(ctx)
	}
	return ctxbase.ConfigFor(ctx).GetInputDebounceMs()
}

// validationMessages returns a field's resolved ValidationMessages. Messages
// set statically are the application's own interface text, translated as
// static labels are (config.TranslateText); a ValidationMessagesFn's are used
// as it returns them.
func validationMessages(ctx any, messages map[string]string, static bool) map[string]string {
	if !static || len(messages) == 0 {
		return messages
	}
	translated := make(map[string]string, len(messages))
	for key, message := range messages {
		translated[key], _ = i18n.AutoText(ctx, message)
	}
	return translated
}
