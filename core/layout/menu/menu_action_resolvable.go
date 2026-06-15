package menu

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type MenuActionResolvable[Context context.CustomContext, T core.Model] struct {
	actions.ActionResolvable[Context, Context, T]
	TopSeparatorBool    tools.Resolvable[Context, bool]
	BottomSeparatorBool tools.Resolvable[Context, bool]
}

func NewResolvableMenuAction[Context context.CustomContext, T core.Model](name string) *MenuActionResolvable[Context, T] {
	return &MenuActionResolvable[Context, T]{
		ActionResolvable: *actions.NewActionResolvable[Context, T](name, resolvers.MenuResolver, routes.DefaultMenuActionPrefix),
	}
}

func (mar *MenuActionResolvable[Context, T]) Callback(fn func(ctx Context)) *MenuActionResolvable[Context, T] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		"/header-actions/"+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*MenuActionResolvable[Context, T], Context](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Label(label string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Icon(icon *icon.Icon) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ShortCut(shortcut string) *MenuActionResolvable[Context, T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ShortCutFn(shortcut func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, func(ctx Context) *shortcuts.Shortcut {
		str := shortcut(ctx)
		s := shortcuts.NewShortcut(str)
		return s
	})
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Disabled(disabled bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) DisabledFn(disabled func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Attributes(attributes map[string]any) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) AttributesFn(attributes func(ctx Context) map[string]any) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TopSeparator() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.TopSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TopSeparatorFn(topSeparator func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) BottomSeparator() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) BottomSeparatorFn(bottomSeparator func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmation() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessage(message string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessageFn(message func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// Other

func (rma *MenuActionResolvable[Context, T]) Resolve(ctx Context) *MenuActionConcrete {
	return &MenuActionConcrete{
		IActionConcrete:     rma.ActionResolvable.Resolve(ctx),
		TopSeparatorBool:    rma.TopSeparatorBool.Get(ctx),
		BottomSeparatorBool: rma.BottomSeparatorBool.Get(ctx),
	}
}
