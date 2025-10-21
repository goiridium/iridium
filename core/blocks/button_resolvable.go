package blocks

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

// All resolvable fields need to allow the context to be passe in
// You then will register a specific resolver for that context and for the type if applicable
// Contexts should have methods to auto generate themselves based off the request. (may not be possible)
// Regardless, this hard setting of the context is silly.
// Either set it hard, or make it dynamic.

type ButtonResolvable[Context context.CustomContext] struct {
	NameStr                  string
	LabelStr                 util.Resolvable[Context, string]
	IconObj                  util.Resolvable[Context, *icon.Icon]
	StyleStr                 util.Resolvable[Context, config.ButtonStyle]
	SizeStr                  util.Resolvable[Context, config.ButtonSize]
	DisabledBool             util.Resolvable[Context, bool]
	ShortcutObj              util.Resolvable[Context, *shortcuts.Shortcut]
	HideShortCutBool         util.Resolvable[Context, bool]
	RequiresConfirmationBool util.Resolvable[Context, bool]
	ConfirmationMessageStr   util.Resolvable[Context, string]
	ConfirmationTitleStr     util.Resolvable[Context, string]
	AttributesMap            util.Resolvable[Context, map[string]any]
}

func NewButtonResolvable[Context context.CustomContext](name string) *ButtonResolvable[Context] {
	return &ButtonResolvable[Context]{
		NameStr:       name,
		LabelStr:      util.Resolvable[Context, string]{StaticValue: name},
		AttributesMap: util.Resolvable[Context, map[string]any]{StaticValue: map[string]any{}, IsStatic: true},
	}
}

// Setters
func (br *ButtonResolvable[Context]) Label(label string) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable[Context]) LabelFn(label func(ctx Context) string) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable[Context]) Icon(icon *icon.Icon) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.IconObj, icon)
	return br
}

func (br *ButtonResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.IconObj, icon)
	return br
}

func (br *ButtonResolvable[Context]) Style(style config.ButtonStyle) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.StyleStr, style)
	return br
}

func (br *ButtonResolvable[Context]) StyleFn(style func(ctx Context) config.ButtonStyle) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.StyleStr, style)
	return br
}

func (br *ButtonResolvable[Context]) Size(size config.ButtonSize) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.SizeStr, size)
	return br
}

func (br *ButtonResolvable[Context]) SizeFn(size func(ctx Context) config.ButtonSize) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.SizeStr, size)
	return br
}

func (br *ButtonResolvable[Context]) Disabled(disabled bool) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.DisabledBool, disabled)
	return br
}

func (br *ButtonResolvable[Context]) DisabledFn(disabled func(ctx Context) bool) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.DisabledBool, disabled)
	return br
}

func (br *ButtonResolvable[Context]) Shortcut(shortcut string) *ButtonResolvable[Context] {
	s := shortcuts.NewShortcut(shortcut)
	util.SetFieldValue(&br.ShortcutObj, s)
	return br
}

func (br *ButtonResolvable[Context]) ShortcutFn(shortcut func(ctx Context) *shortcuts.Shortcut) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.ShortcutObj, shortcut)
	return br
}

func (br *ButtonResolvable[Context]) HideShortcut() *ButtonResolvable[Context] {
	util.SetFieldValue(&br.HideShortCutBool, true)
	return br
}

func (br *ButtonResolvable[Context]) HideShortcutFn(hideShortcut func(ctx Context) bool) *ButtonResolvable[Context] {
	util.SetFieldValue(&br.HideShortCutBool, hideShortcut)
	return br
}

func (mar *ButtonResolvable[Context]) RequiresConfirmation() *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.RequiresConfirmationBool, true)
	return mar
}

func (mar *ButtonResolvable[Context]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationMessage(message string) *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationMessageFn(message func(ctx Context) string) *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationTitle(title string) *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationTitleStr, title)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationTitleFn(title func(ctx Context) string) *ButtonResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationTitleStr, title)
	return mar
}

func (br *ButtonResolvable[Context]) ResolveToConcrete(ctx Context) *ButtonConcrete {
	return &ButtonConcrete{
		NameStr:                  br.NameStr,
		LabelStr:                 br.LabelStr.Get(ctx),
		StyleStr:                 br.StyleStr.Get(ctx),
		SizeStr:                  br.SizeStr.Get(ctx),
		IconObj:                  br.IconObj.Get(ctx),
		DisabledBool:             br.DisabledBool.Get(ctx),
		ShortcutObj:              br.ShortcutObj.Get(ctx),
		HideShortCutBool:         br.HideShortCutBool.Get(ctx),
		RequiresConfirmationBool: br.RequiresConfirmationBool.Get(ctx),
		ConfirmationMessageStr:   br.ConfirmationMessageStr.Get(ctx),
		ConfirmationTitleStr:     br.ConfirmationTitleStr.Get(ctx),
		AttributesMap:            br.AttributesMap.Get(ctx),
	}
}

func (br *ButtonResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*ButtonResolvable[Context], *ButtonConcrete, Context](
		ctx, resolvers.ButtonResolver, views.Button, br,
	)
}

func (br *ButtonResolvable[Context]) ISetAttributes(attributes map[string]any) {
	util.SetFieldValue(&br.AttributesMap, attributes)
}
