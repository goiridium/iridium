package blocks

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	irctx "github.com/iridiumgo/iridium/core/context"
)

func RegisterButtonResolvers[T core.Model]() {
	// Record-scoped action context: ButtonResolvable[*RecordActionContext[T]] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*irctx.RecordActionContext[T]], *ButtonConcrete, *irctx.RecordActionContext[T]](
		resolvers.ButtonResolver,
		func(ctx *irctx.RecordActionContext[T], v *ButtonResolvable[*irctx.RecordActionContext[T]]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)

	// Generic action context: ButtonResolvable[*Action] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*irctx.Action], *ButtonConcrete, *irctx.Action](
		resolvers.ButtonResolver,
		func(ctx *irctx.Action, v *ButtonResolvable[*irctx.Action]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func RegisterButtonResolversWithContext[Ctx irctx.CustomContext]() {
	bootstrap.RegisterContextResolver[*ButtonResolvable[Ctx], *ButtonConcrete, Ctx](
		resolvers.ButtonResolver,
		func(ctx Ctx, v *ButtonResolvable[Ctx]) (*ButtonConcrete, error) {
			return resolveButton(ctx, v), nil
		},
	)
}

func resolveButton[Context irctx.CustomContext](ctx Context, v *ButtonResolvable[Context]) *ButtonConcrete {
	return &ButtonConcrete{
		NameStr:                  v.NameStr,
		LabelStr:                 v.LabelStr.Get(ctx),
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
		AttributesMap:            v.AttributesMap.Get(ctx),
	}
}
