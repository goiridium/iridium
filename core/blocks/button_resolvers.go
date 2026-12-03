package blocks

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterButtonResolvers[T core.Model]() {
	RegisterButtonResolversWithContext[*ctxaction.RecordActionContext[T]]()
	RegisterButtonResolversWithContext[*ctxaction.Action]()
}

func RegisterButtonResolversWithContext[Ctx ctxbase.CustomContext]() {
	registerButtonResolverOnce[*ButtonResolvable[Ctx]](func() {
		registerButtonResolversWithContext[Ctx]()
	})
}

func registerButtonResolversWithContext[Ctx ctxbase.CustomContext]() {
	registry.RegisterContextResolver[*ButtonResolvable[Ctx], *ButtonConcrete, Ctx](
		resolvers.ButtonResolver,
		func(ctx Ctx, v *ButtonResolvable[Ctx]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func registerLegacyButtonResolvers[T core.Model]() {
	// Record-scoped action context: ButtonResolvable[*RecordActionContext[T]] -> *ButtonConcrete
	registry.RegisterContextResolver[*ButtonResolvable[*ctxaction.RecordActionContext[T]], *ButtonConcrete, *ctxaction.RecordActionContext[T]](
		resolvers.ButtonResolver,
		func(ctx *ctxaction.RecordActionContext[T], v *ButtonResolvable[*ctxaction.RecordActionContext[T]]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)

	// Generic action context: ButtonResolvable[*Action] -> *ButtonConcrete
	registry.RegisterContextResolver[*ButtonResolvable[*ctxaction.Action], *ButtonConcrete, *ctxaction.Action](
		resolvers.ButtonResolver,
		func(ctx *ctxaction.Action, v *ButtonResolvable[*ctxaction.Action]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func resolveButton[Context ctxbase.CustomContext](ctx Context, v *ButtonResolvable[Context]) *ButtonConcrete {
	return &ButtonConcrete{
		NameStr:                  v.NameStr,
		LabelStr:                 v.LabelStr.Get(ctx),
		TooltipStr:               v.TooltipStr.Get(ctx),
		StyleStr:                 v.StyleStr.Get(ctx),
		SizeStr:                  v.SizeStr.Get(ctx),
		IconObj:                  v.IconObj.Get(ctx),
		DisabledBool:             v.DisabledBool.Get(ctx),
		HiddenBool:               v.HiddenBool.Get(ctx),
		ShortcutObj:              v.ShortcutObj.Get(ctx),
		HideShortcutBool:         v.HideShortcutBool.Get(ctx),
		RequiresConfirmationBool: v.RequiresConfirmationBool.Get(ctx),
		ConfirmationMessageStr:   v.ConfirmationMessageStr.Get(ctx),
		ConfirmationTitleStr:     v.ConfirmationTitleStr.Get(ctx),
		IsHTMLLinkBool:           v.IsHTMLLinkBool.Get(ctx),
		AttributesMap:            v.AttributesMap.Get(ctx),
	}
}
