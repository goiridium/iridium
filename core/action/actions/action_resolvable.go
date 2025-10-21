package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type ActionResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	ActionRouting[Context]
	ButtonObj blocks.ButtonResolvable[Context]
}

func NewActionResolvable[Context context.CustomContext](name string) *ActionResolvable[Context] {
	return &ActionResolvable[Context]{
		ActionRouting: *NewActionRouting[Context](name),
		ButtonObj:     *blocks.NewButtonResolvable[Context](name),
		Actionable:    traits.NewActionable(),
	}
}

// Setters
func (mar *ActionResolvable[Context]) Callback(fn func(ctx Context)) *ActionResolvable[Context] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*ActionResolvable[Context], Context](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *ActionResolvable[Context]) Label(label string) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[Context]) LabelFn(label func(ctx Context) string) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[Context]) Icon(icon *icon.Icon) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[Context]) ShortCut(shortcut string) *ActionResolvable[Context] {
	s := shortcuts.NewShortcut(shortcut)
	util.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *ActionResolvable[Context]) ShortCutFn(shortcut func(ctx Context) *shortcuts.Shortcut) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.ShortcutObj, shortcut)
	return mar
}

func (mar *ActionResolvable[Context]) Disabled(disabled bool) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[Context]) DisabledFn(disabled func(ctx Context) bool) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[Context]) Attributes(attributes map[string]any) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[Context]) AttributesFn(attributes func(ctx Context) map[string]any) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[Context]) RequiresConfirmation() *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *ActionResolvable[Context]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *ActionResolvable[Context]) ConfirmationMessage(message string) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *ActionResolvable[Context]) ConfirmationMessageFn(message func(ctx Context) string) *ActionResolvable[Context] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (ar *ActionResolvable[Context]) Resolve(ctx Context) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ActionResolvable[Context], *ActionConcrete, Context](
		ctx, resolvers.BaseActionResolver, ar,
	)
}

func (ar *ActionResolvable[Context]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ActionResolvable[Context], *ActionConcrete, Context](
		httpWriter, httpRequest, resolvers.BaseActionResolver, ar,
	)
}
