package blocks

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	irctx "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
)

func RegisterButtonResolvers[T core.Model]() {
	RegisterButtonResolversWithContext[*ctxAction.RecordActionContext[T]]()
	RegisterButtonResolversWithContext[*ctxAction.Action]()
}

func RegisterButtonResolversWithContext[Ctx irctx.CustomContext]() {
	registerButtonResolverOnce[*ButtonResolvable[Ctx]](func() {
		registerButtonResolversWithContext[Ctx]()
	})
}

func registerButtonResolversWithContext[Ctx irctx.CustomContext]() {
	bootstrap.RegisterContextResolver[*ButtonResolvable[Ctx], *ButtonConcrete, Ctx](
		resolvers.ButtonResolver,
		func(ctx Ctx, v *ButtonResolvable[Ctx]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func registerLegacyButtonResolvers[T core.Model]() {
	// Record-scoped action context: ButtonResolvable[*RecordActionContext[T]] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*ctxAction.RecordActionContext[T]], *ButtonConcrete, *ctxAction.RecordActionContext[T]](
		resolvers.ButtonResolver,
		func(ctx *ctxAction.RecordActionContext[T], v *ButtonResolvable[*ctxAction.RecordActionContext[T]]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)

	// Generic action context: ButtonResolvable[*Action] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*ctxAction.Action], *ButtonConcrete, *ctxAction.Action](
		resolvers.ButtonResolver,
		func(ctx *ctxAction.Action, v *ButtonResolvable[*ctxAction.Action]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func resolveButton[Context irctx.CustomContext](ctx Context, v *ButtonResolvable[Context]) *ButtonConcrete {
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
		HideShortCutBool:         v.HideShortCutBool.Get(ctx),
		RequiresConfirmationBool: v.RequiresConfirmationBool.Get(ctx),
		ConfirmationMessageStr:   v.ConfirmationMessageStr.Get(ctx),
		ConfirmationTitleStr:     v.ConfirmationTitleStr.Get(ctx),
		IsHTMLLinkBool:           v.IsHTMLLinkBool.Get(ctx),
		AttributesMap:            v.AttributesMap.Get(ctx),
	}
}
