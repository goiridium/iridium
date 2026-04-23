package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type ActionResolvable[RoutingContext context.CustomContext, ButtonContext context.CustomContext, T core.Model] struct {
	*traits.Actionable
	ActionRouting[RoutingContext]
	ButtonObj    blocks.ButtonResolvable[ButtonContext]
	routeprefix  string
	SlugResolver routes.SlugResolverConfig
	ModelDriver  driver.IDriver[T]
	Resolver     string
	Registerable net.NetRegisterable
}

func NewActionResolvable[Context context.CustomContext, T core.Model](name string, resolver string, routeprefix string) *ActionResolvable[Context, Context, T] {
	return NewActionResolvableDisparate[Context, Context, T](name, resolver, routeprefix)
}

func NewRecordActionResolvable[Context context.CustomContext, T core.Model](name string, resolver string, routeprefix string, d driver.IDriver[T]) *ActionResolvable[Context, Context, T] {
	return NewRecordActionResolvableDisparate[Context, Context, T](name, resolver, routeprefix, d)
}

func NewActionResolvableDisparate[RoutingContext context.CustomContext, ButtonContext context.CustomContext, T core.Model](
	name string,
	resolver string,
	routeprefix string,
) *ActionResolvable[RoutingContext, ButtonContext, T] {
	return &ActionResolvable[RoutingContext, ButtonContext, T]{
		ActionRouting: *NewActionRouting[RoutingContext](name),
		ButtonObj:     *blocks.NewButtonResolvable[ButtonContext](name),
		Actionable:    traits.NewActionable(),
		SlugResolver:  routes.DefaultSlugResolver,
		Resolver:      resolvers.BaseActionResolver,
		routeprefix:   routeprefix,
	}
}

func NewRecordActionResolvableDisparate[RoutingContext context.CustomContext, ButtonContext context.CustomContext, T core.Model](
	name string,
	resolver string,
	routeprefix string,
	d driver.IDriver[T],
) *ActionResolvable[RoutingContext, ButtonContext, T] {
	x := NewActionResolvableDisparate[RoutingContext, ButtonContext, T](name, resolver, routeprefix)
	x.SlugResolver = routes.IdSlugResolver
	x.ModelDriver = d
	return x
}

// Setters
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Callback(fn func(ctx RoutingContext)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		mar.routeprefix+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*ActionResolvable[RoutingContext, ButtonContext, T], RoutingContext](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ISetDriver(d driver.IDriver[T]) {
	mar.ModelDriver = d
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Resolve(ctx context.CustomContext) IActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		ctx.(ButtonContext), mar.Resolver, mar,
	)
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) GetActionable() *traits.Actionable {
	return mar.Actionable
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetSlugResolver(resolver routes.SlugResolverConfig) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.SlugResolver = resolver
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetRoutePrefix(prefix string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.routeprefix = prefix
	return mar
}

func (ar *ActionResolvable[RoutingContext, ButtonContext, T]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		httpWriter, httpRequest, ar.Resolver, ar,
	)
}

// Setters

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Driver(d driver.IDriver[T]) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.ModelDriver = d
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Label(label string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) LabelFn(label func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Icon(icon *icon.Icon) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) IconFn(icon func(ctx ButtonContext) *icon.Icon) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ShortCut(shortcut string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ShortCutFn(shortcut func(ctx ButtonContext) *shortcuts.Shortcut) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, shortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Disabled(disabled bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) DisabledFn(disabled func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Hidden() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, true)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HiddenFn(fn func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, fn)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HideShortcut(hideShortcut bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HideShortcutFn(hideShortcut func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Primary() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStylePrimary)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Secondary() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleSecondary)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Destructive() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleDestructive)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Outline() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleOutline)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Ghost() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleGhost)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Link() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleLink)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Style(style config.ButtonStyle) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) StyleFn(style func(ctx ButtonContext) config.ButtonStyle) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Small() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeSmall)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Medium() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeMedium)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Large() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeLarge)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Size(size config.ButtonSize) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SizeFn(size func(ctx ButtonContext) config.ButtonSize) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Attributes(attributes map[string]any) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) AttributesFn(attributes func(ctx ButtonContext) map[string]any) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) RequiresConfirmation() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) RequiresConfirmationFn(requiresConfirmation func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationMessage(message string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationMessageFn(message func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationTitle(title string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationTitleFn(title func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ModalTitle is a placeholder setter for the modal dialog title. It is not yet
// wired through to the modal renderer; calling it surfaces an assertion in
// development so the missing wiring is loud rather than silent.
//
// TODO: plumb title/description through to the modal component and remove the assertion.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalTitle(title string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	logger.Assert("ModalTitle is not yet implemented; value will be ignored")
	return mar
}

// ModalDescription is a placeholder setter for the modal dialog description.
// See ModalTitle.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalDescription(description string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	logger.Assert("ModalDescription is not yet implemented; value will be ignored")
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalForm(f net.NetRegisterable) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.Actionable.PrefixedSubActionable(mar.routeprefix+mar.GetName()+"/modal", f.GetActionable())
	mar.Actionable.Register(mar.routeprefix+mar.GetName()+"/modal", func(route string, mux wrapper.IMux) {
		f.SetSlug(route)
		f.RegisterRoutes(mux)
	})
	mar.Registerable = f
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Copy() IActionResolvable[T] {
	return &ActionResolvable[RoutingContext, ButtonContext, T]{
		Actionable:    mar.Actionable.DeepCopy(),
		ActionRouting: *mar.ActionRouting.DeepCopy(),
		ButtonObj:     *mar.ButtonObj.Copy(),
		routeprefix:   mar.routeprefix,
		SlugResolver:  mar.SlugResolver,
		ModelDriver:   mar.ModelDriver,
		Resolver:      mar.Resolver,
	}
}
