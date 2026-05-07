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
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type ActionResolvable[RoutingContext context.CustomContext, ButtonContext context.CustomContext, T core.Model] struct {
	*traits.Actionable
	ActionRouting[RoutingContext]
	ButtonObj        blocks.ButtonResolvable[ButtonContext]
	routeprefix      string
	SlugResolver     routes.SlugResolverConfig
	ModelDriver      driver.IDriver[T]
	Resolver         string
	Registerable     net.NetRegisterable
	modalTitle       string
	modalDescription string
	modalSubmitLabel string
	modalSize        string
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

// ModalTitle sets the title rendered above the form when this action opens
// a modal sub-form (see ModalForm).  Standalone actions ignore it.
//
// Resolution-time: the value is captured here and forwarded to the form
// when its routes are registered (i.e. at panel boot).  Calling order
// between ModalTitle / ModalDescription / ModalSubmitLabel / ModalForm is
// not significant — whichever sets a value last wins.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalTitle(title string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalTitle = title
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalDescription sets the descriptive subtitle rendered under the modal
// title.  See ModalTitle for resolution-time behaviour.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalDescription(description string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalDescription = description
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSubmitLabel overrides the default "Submit" text on the modal form's
// submit button.  Useful for actions whose semantics differ from a generic
// submit — e.g. "Delete" on a destructive action, "Send" on a notification.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSubmitLabel(label string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalSubmitLabel = label
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSize sets the rendered width of the modal.  Pass one of the
// form.ModalSize constants (sm/md/lg/xl/full) — kept as a string here so
// the action package doesn't have to import core/form.  Empty string falls
// back to the default (medium).
//
// Convenience wrappers (ModalSm / ModalMd / ModalLg / ModalXl / ModalFull)
// avoid making callers import the constants for the common cases.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSize(size string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalSize = size
	mar.applyModalChromeIfRegistered()
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSm() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize("sm")
}
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalMd() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize("md")
}
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalLg() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize("lg")
}
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalXl() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize("xl")
}
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalFull() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize("full")
}

// ModalForm registers a form to render inside a modal when this action's
// button is clicked. The form is registered as a sub-actionable under the
// action's slug; HTMX fetches the form HTML into #modal-content via the
// data-modal-url attribute set on the action's button (see
// action_resolvers.go).
//
// You don't need to also call Callback() — ModalForm is enough on its own.
// The form's own .Action(...) callback handles submission; the action
// button's only job is to open the modal.  ModalForm registers the
// action's slug so the resolver can build the right data-modal-url even
// without a Callback present.
//
// If the form implements net.ModalConfigurable (any *form.FormResolvable[T]
// does), the action's ModalTitle / ModalDescription / ModalSubmitLabel /
// ModalSize are forwarded into a ModalHeader on the form so the rendered
// HTML carries a header with title + description and a custom
// submit-button label.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalForm(f net.NetRegisterable) *ActionResolvable[RoutingContext, ButtonContext, T] {
	// Capture the action's slug so the resolver can build a correct
	// data-modal-url even if the user didn't also call Callback().  Without
	// this, ActionRouting.SlugStr stays empty and the modal-url ends up
	// pointing at the panel root + "/modal/form" — silently broken.
	mar.Actionable.Register(
		mar.routeprefix+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
		},
	)

	mar.Actionable.PrefixedSubActionable(mar.routeprefix+mar.GetName()+"/modal", f.GetActionable())
	mar.Actionable.Register(mar.routeprefix+mar.GetName()+"/modal", func(route string, mux wrapper.IMux) {
		f.SetSlug(route)
		f.RegisterRoutes(mux)
	})
	mar.Registerable = f
	mar.applyModalChromeIfRegistered()
	return mar
}

// applyModalChromeIfRegistered forwards the currently-stashed modal
// title / description / submit-label / size onto the registered form.
// Called any time one of those values (or the form itself) is set, so
// callers can supply them in any order.
//
// No-op if either no form has been registered yet or the form doesn't
// implement net.ModalConfigurable (anything that isn't a form will fall
// into this bucket — silently ignored is intentional).
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) applyModalChromeIfRegistered() {
	if mar.Registerable == nil {
		return
	}
	cfg, ok := mar.Registerable.(net.ModalConfigurable)
	if !ok {
		return
	}
	cfg.WithModalChrome(mar.modalTitle, mar.modalDescription, mar.modalSubmitLabel, mar.modalSize)
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Copy() IActionResolvable[T] {
	return &ActionResolvable[RoutingContext, ButtonContext, T]{
		Actionable:       mar.Actionable.DeepCopy(),
		ActionRouting:    *mar.ActionRouting.DeepCopy(),
		ButtonObj:        *mar.ButtonObj.Copy(),
		routeprefix:      mar.routeprefix,
		SlugResolver:     mar.SlugResolver,
		ModelDriver:      mar.ModelDriver,
		Resolver:         mar.Resolver,
		modalTitle:       mar.modalTitle,
		modalDescription: mar.modalDescription,
		modalSubmitLabel: mar.modalSubmitLabel,
		modalSize:        mar.modalSize,
	}
}
