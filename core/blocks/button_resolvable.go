package blocks

import (
	"maps"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/attributes/shortcuts"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ButtonResolvable[Context ctxbase.CustomContext] struct {
	NameStr                    string
	LabelStr                   tools.Resolvable[Context, string]
	TooltipStr                 tools.Resolvable[Context, string]
	IconObj                    tools.Resolvable[Context, *icon.Icon]
	StyleStr                   tools.Resolvable[Context, config.ButtonStyle]
	SizeStr                    tools.Resolvable[Context, config.ButtonSize]
	DisabledBool               tools.Resolvable[Context, bool]
	HiddenBool                 tools.Resolvable[Context, bool]
	ShortcutObj                tools.Resolvable[Context, *shortcuts.Shortcut]
	HideShortcutBool           tools.Resolvable[Context, bool]
	RequiresConfirmationBool   tools.Resolvable[Context, bool]
	ConfirmationMessageStr     tools.Resolvable[Context, string]
	ConfirmationTitleStr       tools.Resolvable[Context, string]
	ConfirmationButtonLabelStr tools.Resolvable[Context, string]
	IsHTMLLinkBool             tools.Resolvable[Context, bool]
	AttributesMap              tools.Resolvable[Context, map[string]any]
}

func NewButtonResolvable[Context ctxbase.CustomContext](name string) *ButtonResolvable[Context] {
	RegisterButtonResolversWithContext[Context]()
	return &ButtonResolvable[Context]{
		NameStr:       name,
		LabelStr:      tools.Resolvable[Context, string]{StaticValue: name},
		AttributesMap: tools.Resolvable[Context, map[string]any]{StaticValue: map[string]any{}, IsStatic: true},
	}
}

// Setters
func (br *ButtonResolvable[Context]) Label(label string) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable[Context]) LabelFn(label func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable[Context]) Tooltip(tip string) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.TooltipStr, tip)
	return br
}

func (br *ButtonResolvable[Context]) TooltipFn(fn func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.TooltipStr, fn)
	return br
}

func (br *ButtonResolvable[Context]) Icon(icon *icon.Icon) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.IconObj, icon)
	return br
}

func (br *ButtonResolvable[Context]) IconFn(icon func(ctx Context) (*icon.Icon, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.IconObj, icon)
	return br
}

// HTMLLink renders this button as an HTML anchor rather than a form button.
func (br *ButtonResolvable[Context]) HTMLLink(on ...bool) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.IsHTMLLinkBool, len(on) == 0 || on[0])
	return br
}

// HTMLLinkFn is the per-request variant of HTMLLink.
func (br *ButtonResolvable[Context]) HTMLLinkFn(fn func(ctx Context) (bool, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.IsHTMLLinkBool, fn)
	return br
}

func (br *ButtonResolvable[Context]) Style(style config.ButtonStyle) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.StyleStr, style)
	return br
}

func (br *ButtonResolvable[Context]) StyleFn(style func(ctx Context) (config.ButtonStyle, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.StyleStr, style)
	return br
}

func (br *ButtonResolvable[Context]) Size(size config.ButtonSize) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.SizeStr, size)
	return br
}

func (br *ButtonResolvable[Context]) SizeFn(size func(ctx Context) (config.ButtonSize, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.SizeStr, size)
	return br
}

func (br *ButtonResolvable[Context]) Disabled(on ...bool) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.DisabledBool, len(on) == 0 || on[0])
	return br
}

func (br *ButtonResolvable[Context]) DisabledFn(disabled func(ctx Context) (bool, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.DisabledBool, disabled)
	return br
}

func (br *ButtonResolvable[Context]) Hidden(on ...bool) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.HiddenBool, len(on) == 0 || on[0])
	return br
}

func (br *ButtonResolvable[Context]) HiddenFn(fn func(ctx Context) (bool, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.HiddenBool, fn)
	return br
}

func (br *ButtonResolvable[Context]) Shortcut(shortcut string) *ButtonResolvable[Context] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&br.ShortcutObj, s)
	return br
}

func (br *ButtonResolvable[Context]) ShortcutFn(shortcut func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.ShortcutObj, tools.MapFn(shortcut, shortcuts.NewShortcut))
	return br
}

func (br *ButtonResolvable[Context]) HideShortcut(on ...bool) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.HideShortcutBool, len(on) == 0 || on[0])
	return br
}

func (br *ButtonResolvable[Context]) HideShortcutFn(hideShortcut func(ctx Context) (bool, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.HideShortcutBool, hideShortcut)
	return br
}

func (mar *ButtonResolvable[Context]) RequiresConfirmation(on ...bool) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.RequiresConfirmationBool, len(on) == 0 || on[0])
	return mar
}

func (mar *ButtonResolvable[Context]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) (bool, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationMessage(message string) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationMessageFn(message func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationTitle(title string) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationTitleStr, title)
	return mar
}

func (mar *ButtonResolvable[Context]) ConfirmationTitleFn(title func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationButtonLabel sets the label of the button that confirms. Without
// one, it is the button's own label.
func (mar *ButtonResolvable[Context]) ConfirmationButtonLabel(label string) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationButtonLabelStr, label)
	return mar
}

// ConfirmationButtonLabelFn is the callback variant of ConfirmationButtonLabel.
func (mar *ButtonResolvable[Context]) ConfirmationButtonLabelFn(label func(ctx Context) (string, error)) *ButtonResolvable[Context] {
	tools.SetFieldValue(&mar.ConfirmationButtonLabelStr, label)
	return mar
}

func (br *ButtonResolvable[Context]) ResolveToConcrete(ctx Context) *ButtonConcrete {
	return registry.MustResolveConcreteWithContext[*ButtonResolvable[Context], *ButtonConcrete, Context](
		ctx, resolvers.ButtonResolver, br,
	)
}

func (br *ButtonResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return registry.MustResolveComponentFromResolvableWithContext[*ButtonResolvable[Context], *ButtonConcrete, Context](
		ctx, resolvers.ButtonResolver, viewname.Button, br,
	)
}

// Attributes sets extra HTML attributes on the button. A class joins the
// button's own classes.
func (br *ButtonResolvable[Context]) Attributes(attributes templ.Attributes) *ButtonResolvable[Context] {
	tools.SetFieldValue(&br.AttributesMap, map[string]any(attributes))
	return br
}

func (br *ButtonResolvable[Context]) Copy() *ButtonResolvable[Context] {
	// Deep copy the attributes map
	copiedAttrs := make(map[string]any)
	if br.AttributesMap.StaticValue != nil {
		maps.Copy(copiedAttrs, br.AttributesMap.StaticValue)
	}

	return &ButtonResolvable[Context]{
		NameStr:                    br.NameStr,
		LabelStr:                   br.LabelStr,
		TooltipStr:                 br.TooltipStr,
		IconObj:                    br.IconObj,
		StyleStr:                   br.StyleStr,
		SizeStr:                    br.SizeStr,
		DisabledBool:               br.DisabledBool,
		HiddenBool:                 br.HiddenBool,
		ShortcutObj:                br.ShortcutObj,
		HideShortcutBool:           br.HideShortcutBool,
		RequiresConfirmationBool:   br.RequiresConfirmationBool,
		ConfirmationMessageStr:     br.ConfirmationMessageStr,
		ConfirmationTitleStr:       br.ConfirmationTitleStr,
		ConfirmationButtonLabelStr: br.ConfirmationButtonLabelStr,
		IsHTMLLinkBool:             br.IsHTMLLinkBool,
		AttributesMap: tools.Resolvable[Context, map[string]any]{
			StaticValue: copiedAttrs,
			IsStatic:    br.AttributesMap.IsStatic,
			Resolver:    br.AttributesMap.Resolver,
		},
	}
}
