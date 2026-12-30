package blocks

import (
	"unicode/utf8"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/i18n"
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
	button := &ButtonConcrete{
		NameStr:                    v.NameStr,
		LabelStr:                   v.LabelStr.Get(ctx),
		TooltipStr:                 v.TooltipStr.Get(ctx),
		StyleStr:                   v.StyleStr.Get(ctx),
		SizeStr:                    v.SizeStr.Get(ctx),
		IconObj:                    v.IconObj.Get(ctx),
		DisabledBool:               v.DisabledBool.Get(ctx),
		HiddenBool:                 v.HiddenBool.Get(ctx),
		ShortcutObj:                v.ShortcutObj.Get(ctx),
		HideShortcutBool:           v.HideShortcutBool.Get(ctx),
		RequiresConfirmationBool:   v.RequiresConfirmationBool.Get(ctx),
		ConfirmationMessageStr:     v.ConfirmationMessageStr.Get(ctx),
		ConfirmationTitleStr:       v.ConfirmationTitleStr.Get(ctx),
		ConfirmationButtonLabelStr: v.ConfirmationButtonLabelStr.Get(ctx),
		IsHTMLLinkBool:             v.IsHTMLLinkBool.Get(ctx),
		AttributesMap:              v.AttributesMap.Get(ctx),
	}
	nameConfirmation(ctx, button)
	return button
}

// longestTooltipName is the most characters of a tooltip that read as a
// button's label. A longer one explains the button.
const longestTooltipName = 40

// nameConfirmation gives a button that asks before it runs the title and the
// confirm button's label the app didn't set. Both name the button, "Delete?"
// and "Delete": by its label or, for an icon without one, by its aria-label
// or a short tooltip. A button without any keeps the dialog's own words.
func nameConfirmation(ctx ctxbase.CustomContext, button *ButtonConcrete) {
	if !button.RequiresConfirmationBool {
		return
	}
	name := button.LabelStr
	if name == "" {
		name, _ = button.AttributesMap["aria-label"].(string)
	}
	if name == "" && utf8.RuneCountInString(button.TooltipStr) <= longestTooltipName {
		name = button.TooltipStr
	}
	if name == "" {
		return
	}
	if button.ConfirmationTitleStr == "" {
		button.ConfirmationTitleStr = i18n.T(ctx, "ui.confirm.title_action", name)
	}
	if button.ConfirmationButtonLabelStr == "" {
		button.ConfirmationButtonLabelStr = name
	}
}
