package menu

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type MenuActionResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	actions.ActionRouting[Context]

	NameStr                  string
	LabelStr                 util.Resolvable[Context, string]
	IconObj                  util.Resolvable[Context, *icon.Icon]
	ShortCutObj              util.Resolvable[Context, *shortcuts.Shortcut]
	DisabledBool             util.Resolvable[Context, bool]
	AttributesMap            util.Resolvable[Context, map[string]any]
	TopSeparatorBool         util.Resolvable[Context, bool]
	BottomSeparatorBool      util.Resolvable[Context, bool]
	RequiresConfirmationBool util.Resolvable[Context, bool]
	ConfirmationMessageStr   util.Resolvable[Context, string]
	ConfirmationTitleStr     util.Resolvable[Context, string]
}

func NewResolvableMenuAction[Context context.CustomContext](name string) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		NameStr:       name,
		ActionRouting: *actions.NewActionRouting[Context](name),
		Actionable:    traits.NewActionable(),
	}
}

// Embedded

func (mar *MenuActionResolvable[Context]) Callback(fn func(ctx Context)) *MenuActionResolvable[Context] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		"/header-actions/"+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*MenuActionResolvable[Context], Context](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *MenuActionResolvable[Context]) Label(label string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) Icon(icon *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCut(shortcut string) *MenuActionResolvable[Context] {
	s := shortcuts.NewShortcut(shortcut)
	util.SetFieldValue(&mar.ShortCutObj, s)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCutFn(shortcut func(ctx Context) *shortcuts.Shortcut) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ShortCutObj, shortcut)
	return mar
}

func (mar *MenuActionResolvable[Context]) Disabled(disabled bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) DisabledFn(disabled func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) Attributes(attributes map[string]any) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) AttributesFn(attributes func(ctx Context) map[string]any) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparator() *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.TopSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparatorFn(topSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparator() *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.BottomSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparatorFn(bottomSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) RequiresConfirmation() *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.RequiresConfirmationBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *MenuActionResolvable[Context]) ConfirmationMessage(message string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

func (mar *MenuActionResolvable[Context]) ConfirmationMessageFn(message func(ctx Context) string) *MenuActionResolvable[Context] {
	util.SetFieldValue(&mar.ConfirmationMessageStr, message)
	return mar
}

// Other

func (rma *MenuActionResolvable[Context]) Resolve(ctx Context) *MenuActionConcrete {

	requiresConfirmation := rma.RequiresConfirmationBool.Get(ctx)
	confirmationMessage := rma.ConfirmationMessageStr.Get(ctx)
	confirmationTitle := rma.ConfirmationTitleStr.Get(ctx)

	att := attributes.ActionAttributes(rma.SlugStr, requiresConfirmation,
		confirmationMessage, confirmationTitle, ctx.GetPanelPath(),
	)

	return &MenuActionConcrete{
		NameStr:         rma.NameStr,
		LabelStr:        rma.LabelStr.Get(ctx),
		IconObj:         rma.IconObj.Get(ctx),
		ShortCutObj:     rma.ShortCutObj.Get(ctx),
		DisabledBool:    rma.DisabledBool.Get(ctx),
		AttributesMap:   att,
		TopSeparator:    rma.TopSeparatorBool.Get(ctx),
		BottomSeparator: rma.BottomSeparatorBool.Get(ctx),
	}
}
