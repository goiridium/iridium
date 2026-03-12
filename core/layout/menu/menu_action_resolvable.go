package menu

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type MenuActionResolvable[Context context.CustomContext] struct {
	actions.ActionResolvable[Context, Context, any] // TODO - update any
	TopSeparatorBool                                tools.Resolvable[Context, bool]
	BottomSeparatorBool                             tools.Resolvable[Context, bool]
}

func NewResolvableMenuAction[Context context.CustomContext](name string) *MenuActionResolvable[Context] {
	return &MenuActionResolvable[Context]{
		ActionResolvable: *actions.NewActionResolvable[Context, any](name, resolvers.MenuResolver, routes.DefaultMenuActionPrefix),
	}
}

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
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context]) Icon(icon *icon.Icon) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCut(shortcut string) *MenuActionResolvable[Context] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *MenuActionResolvable[Context]) ShortCutFn(shortcut func(ctx Context) string) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, func(ctx Context) *shortcuts.Shortcut {
		str := shortcut(ctx)
		s := shortcuts.NewShortcut(str)
		return s
	})
	return mar
}

func (mar *MenuActionResolvable[Context]) Disabled(disabled bool) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) DisabledFn(disabled func(ctx Context) bool) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context]) Attributes(attributes map[string]any) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) AttributesFn(attributes func(ctx Context) map[string]any) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparator() *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.TopSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) TopSeparatorFn(topSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparator() *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) BottomSeparatorFn(bottomSeparator func(ctx Context) bool) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context]) RequiresConfirmation() *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *MenuActionResolvable[Context]) ConfirmationMessage(message string) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *MenuActionResolvable[Context]) ConfirmationMessageFn(message func(ctx Context) string) *MenuActionResolvable[Context] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// Other

func (rma *MenuActionResolvable[Context]) Resolve(ctx Context) *MenuActionConcrete {
	return &MenuActionConcrete{
		IActionConcrete:     rma.ActionResolvable.Resolve(ctx),
		TopSeparatorBool:    rma.TopSeparatorBool.Get(ctx),
		BottomSeparatorBool: rma.BottomSeparatorBool.Get(ctx),
	}
}
