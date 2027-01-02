package actions

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

// ActionResolvable is a general catch-all for actions throughout Iridium.
// We don't attempt to define actions per context, as in say a concrete form of actions for a table,
// or a page header. Instead, we've made this general struct that passes its specificity through different generic
// contexts. RoutingContext handles how we resolve specific resolvable elements that concerns everything about the action
// except how the button is rendered, which is handled via the ButtonContext.
type ActionResolvable[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T core.Model] struct {
	*traits.Actionable
	ActionRouting[RoutingContext]
	ButtonObj        blocks.ButtonResolvable[ButtonContext]
	routeprefix      string
	SlugResolver     routes.SlugResolverConfig
	ModelDriver      driver.Resolvable[*ctxdriver.Resolve, T]
	RecordParamStr   string
	Resolver         string
	Registerable     net.NetRegisterable
	modalTitle       string
	modalDescription string
	modalSubmitLabel string
	modalSize        config.ModalSize
	// modalTitleFn, modalDescriptionFn and modalSubmitLabelFn work out the
	// modal's text per request (ModalTitleFn and friends).
	modalTitleFn       func(ctx ButtonContext) (string, error)
	modalDescriptionFn func(ctx ButtonContext) (string, error)
	modalSubmitLabelFn func(ctx ButtonContext) (string, error)
	// registeredRoute is the route the action was last registered at.
	registeredRoute string
	// callbackRegistered marks an action whose callback route is registered:
	// a later Callback only replaces the function the route calls.
	callbackRegistered bool
	// URLStr makes the action a link (URL, URLFn); NewTabBool opens it in a
	// new tab (OpenInNewTab).
	URLStr     tools.Resolvable[ButtonContext, string]
	NewTabBool tools.Resolvable[ButtonContext, bool]
	// parentAccess is set on an item of a submenu: the request is refused
	// when the submenu's trigger refuses it (its Authorize, Hidden or Disabled), so
	// a branch's guard covers every route under it.
	parentAccess func(ctx RoutingContext) auth.Response
	// menuDisabled is set on an action of a row's menu: whether the button that
	// opens the menu is disabled (SetMenuDisabled).
	menuDisabled *tools.Resolvable[ButtonContext, bool]
	// modalFieldActions are the actions of the modal form's fields
	// (ModalForm), registered under the modal route.
	modalFieldActions *traits.Actionable
	// priority keeps a panel header action in sight in the modern sidebar
	// (Priority).
	priority bool
}

func NewAction[Context ctxbase.CustomContext, T core.Model](name string, resolver string, routeprefix string) *ActionResolvable[Context, Context, T] {
	return NewActionResolvableDisparate[Context, Context, T](name, resolver, routeprefix)
}

func NewRecordAction[Context ctxbase.CustomContext, T core.Model](name string, resolver string, routeprefix string, d ...driver.IDriver[T]) *ActionResolvable[Context, Context, T] {
	return NewRecordActionResolvableDisparate[Context, Context, T](name, resolver, routeprefix, d...)
}

func NewActionResolvableDisparate[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T core.Model](
	name string,
	resolver string,
	routeprefix string,
) *ActionResolvable[RoutingContext, ButtonContext, T] {
	RegisterGeneralAction()
	return &ActionResolvable[RoutingContext, ButtonContext, T]{
		ActionRouting:  *NewActionRouting[RoutingContext](name),
		ButtonObj:      *blocks.NewButtonResolvable[ButtonContext](name),
		Actionable:     traits.NewActionable(),
		SlugResolver:   routes.DefaultSlugResolver,
		Resolver:       resolvers.BaseActionResolver,
		routeprefix:    routeprefix,
		RecordParamStr: "id",
	}
}

func NewRecordActionResolvableDisparate[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T core.Model](
	name string,
	resolver string,
	routeprefix string,
	drivers ...driver.IDriver[T],
) *ActionResolvable[RoutingContext, ButtonContext, T] {
	if len(drivers) > 1 {
		panic("record action accepts at most one driver argument")
	}

	x := NewActionResolvableDisparate[RoutingContext, ButtonContext, T](name, resolver, routeprefix)
	if len(drivers) == 1 {
		x.ModelDriver = driver.Static[*ctxdriver.Resolve, T](drivers[0])
	}
	return x
}

// Callback runs when the action is triggered. Returning an error stops successful response handling and produces an internal server error.
// RoutingContext is generated from the request with the context-specific values for the action.
// Calling it again replaces the callback.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Callback(fn func(ctx RoutingContext) error) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.CallbackFn = fn
	if mar.callbackRegistered {
		return mar
	}
	mar.callbackRegistered = true
	mar.Actionable.RegisterFrom(callbackRoute, mar.registrationRoute(), mar.registerCallback)
	return mar
}

// Sources of the routes an action registers on its own Actionable. A copy
// rebinds them (see Copy), so the copy's routes check the copy.
const (
	callbackRoute = "action/callback"
	slugRoute     = "action/slug"
	modalRoute    = "action/modal"
)

// registerCallback registers the action's callback route.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) registerCallback(route string, mux wrapper.IMux) {
	mar.useRoute(route)
	registry.RegisterAction[*ActionResolvable[RoutingContext, ButtonContext, T], RoutingContext](
		route,
		func(ctx RoutingContext) error {
			if access := mar.access(ctx); !access.Allowed {
				refuse(ctx.GetWriter(), ctx.GetRequest(), access)
				return nil
			}
			if emptyBulkSelection[RoutingContext, T](ctx) {
				i18n.Error(ctx, ctx.GetWriter(), "errors.bad_request", http.StatusBadRequest)
				return nil
			}
			return mar.CallbackFn(ctx)
		},
		mar,
		mux,
	)
}

// useRoute points the action's buttons at route. An action object has one
// route: registered again at another (one table or form definition, or one
// action, used by two pages), every page's buttons post to the last route and
// answer to that page's checks, so it is logged. Build a new definition for
// each page instead, with a function that returns it.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) useRoute(route string) {
	if mar.registeredRoute != "" && mar.registeredRoute != route {
		logger.Warn("action %q is registered at %s and at %s: its buttons on both pages post to %s. Build a new table or form definition (and action) for each page.",
			mar.GetName(), mar.registeredRoute, route, route)
	}
	mar.registeredRoute = route
	mar.ActionRouting.SlugStr = route
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) registrationRoute(suffix ...string) string {
	route := strings.TrimRight(mar.routeprefix, "/") + "/" + strings.TrimLeft(mar.GetSlug(), "/")
	for _, segment := range suffix {
		if segment != "" {
			route += "/" + strings.Trim(segment, "/")
		}
	}
	return route
}

// Authorize authorizes every request to this action's routes (its callback,
// and its modal form with the form's own actions) before they run: a request
// fn denies is answered with the denial, 403 unless it says otherwise
// (auth.DenyAsNotFound, auth.DenyWithStatus), and with its message, which
// htmx shows in the error toast. Hidden and Disabled refuse the routes with
// 403. A second call replaces the first check.
//
// Where the button renders, it is hidden for a request Authorize denies, so
// the check runs on every render of the button (for a row action, on every
// row). A bulk action's button is the exception: its check needs the
// selected records, so the button stays and the route refuses.
//
// A check that returns an error fails the request, as any callback's does
// (see callbackerr): a route answers with the error and doesn't run, and a
// page rendering the button fails rather than show it.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Authorize(fn func(ctx RoutingContext) (auth.Response, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	if fn == nil {
		panic("action authorization callback cannot be nil")
	}
	mar.AuthorizeFn = fn
	return mar
}

// SetDriver gives the action the driver of the table or page that holds it,
// through IActionResolvable. An app sets Driver or DriverFn instead.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetDriver(drFn driver.Resolvable[*ctxdriver.Resolve, T]) {
	mar.ModelDriver = drFn
}

// Resolve returns the action's button for ctx, or nil when it can't be
// resolved (its route didn't resolve, say; the failure is logged).
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Resolve(ctx ctxbase.CustomContext) IActionConcrete {
	// A page's HeaderActions take any action of the model, so an action built
	// for another place (a table's header or row action) can end up rendered
	// with a context it can't use.
	buttonCtx, ok := ctx.(ButtonContext)
	if !ok {
		logger.Assert("action %q is rendered with a %T, but it was built for a %T: use an action made for this place",
			mar.ButtonObj.NameStr, ctx, *new(ButtonContext))
		return nil
	}
	return orNil(registry.MustResolveConcreteWithContext[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		buttonCtx, mar.Resolver, mar,
	))
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) GetActionable() *traits.Actionable {
	return mar.Actionable
}

func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetSlugResolver(resolver routes.SlugResolverConfig) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.SlugResolver = resolver
	return mar
}

// SetMenuDisabled ties the action to the button that opens the row menu it is
// in: while disabled is true the menu can't be opened, and the action's routes
// refuse the request with 403. Not for end user use.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetMenuDisabled(disabled *tools.Resolvable[ButtonContext, bool]) {
	mar.menuDisabled = disabled
}

// SetRecordParam configures the named route value used by a record action.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SetRecordParam(name string) {
	mar.RecordParamStr = name
}

// ResolveRaw is Resolve for a request; nil when the action can't be resolved.
func (ar *ActionResolvable[RoutingContext, ButtonContext, T]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete {
	return orNil(registry.MustResolveConcreteWithRequest[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		httpWriter, httpRequest, ar.Resolver, ar,
	))
}

// orNil returns a nil interface for a nil concrete action: a nil
// *ActionConcrete held in the interface passes a caller's nil check and is
// then dereferenced.
func orNil(concrete *ActionConcrete) IActionConcrete {
	if concrete == nil {
		return nil
	}
	return concrete
}

// Driver sets the driver for this particular action. Drivers are required if the action is model aware, and needs to for example, fetch a model before supplying
// it in the Callback method. General actions like header actions that aren't on record pages don't require a driver.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Driver(d driver.IDriver[T]) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.ModelDriver = driver.Static[*ctxdriver.Resolve, T](d)
	return mar
}

// DriverFn is a callback alias for Driver
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) DriverFn(fn func(ctx *ctxdriver.Resolve) (driver.IDriver[T], error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.ModelDriver = driver.Dynamic[*ctxdriver.Resolve, T](fn)
	return mar
}

// Label sets the label of the action.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Label(label string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

// LabelFn is a callback alias for Label
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) LabelFn(label func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

// Tooltip sets hover help text for this action's rendered button.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Tooltip(tip string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, tip)
	return mar
}

// TooltipFn is a callback alias for Tooltip.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) TooltipFn(fn func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, fn)
	return mar
}

// Icon sets the prefix icon of the action
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Icon(icon *icon.Icon) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

// IconFn is a callback alias for Icon
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) IconFn(icon func(ctx ButtonContext) (*icon.Icon, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

// Shortcut binds a key to this action, written as shortcuts.NewShortcut reads
// it ("N", "Ctrl+K"). A press runs one action: of several on the page with the
// same shortcut, the first in the row, table, form or widget that has focus,
// else the first on the page.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Shortcut(shortcut string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

// ShortcutFn is a callback alias for Shortcut; resolves the shortcut string per request.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ShortcutFn(shortcut func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, tools.MapFn(shortcut, shortcuts.NewShortcut))
	return mar
}

// Disabled renders the action's button disabled and refuses the action's
// routes (its callback and modal form) with 403.
// Use DisabledFn for a per-request decision.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Disabled(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, len(on) == 0 || on[0])
	return mar
}

// DisabledFn is a callback alias for Disabled. It is checked on every request
// to the action's routes as well as when the button renders.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) DisabledFn(disabled func(ctx ButtonContext) (bool, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

// Hidden leaves the action's button out and refuses the action's routes (its
// callback and modal form) with 403.
// Use HiddenFn for a per-request decision.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Hidden(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, len(on) == 0 || on[0])
	return mar
}

// HiddenFn is a callback alias for Hidden. It is checked on every request to
// the action's routes as well as when the button renders.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HiddenFn(fn func(ctx ButtonContext) (bool, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, fn)
	return mar
}

// HideShortcut does not display the shortcut inside the button
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HideShortcut(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortcutBool, len(on) == 0 || on[0])
	return mar
}

// HideShortcutFn is a callback alias for HideShortcut
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) HideShortcutFn(hideShortcut func(ctx ButtonContext) (bool, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortcutBool, hideShortcut)
	return mar
}

// Primary sets the button style to Primary.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Primary() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStylePrimary)
	return mar
}

// Secondary sets the button style to Secondary.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Secondary() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleSecondary)
	return mar
}

// Destructive sets the button style to Destructive.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Destructive() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleDestructive)
	return mar
}

// Outline sets the button style to Outline.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Outline() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleOutline)
	return mar
}

// Ghost sets the button style to Ghost.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Ghost() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleGhost)
	return mar
}

// Link sets the button style to Link: it looks like a link but still runs
// the action. URL makes an action that goes to an address.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Link() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, config.ButtonStyleLink)
	return mar
}

// URL makes the action a link to url: it renders as an <a href> (in a menu
// too) and goes there when clicked, instead of running a callback or opening
// a modal form. The URL is used as given, so build a link into the panel in
// URLFn from ctx.PanelPath() (a page's URL method gives its path within the
// panel, without the panel's own path in front); a javascript: URL is refused.
// Hidden, HiddenFn and Authorize still hide the link, and a disabled link has no
// address. A bulk action's link doesn't carry the selection.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) URL(url string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.URLStr, url)
	return mar
}

// URLFn is URL with the address worked out per request: per row, for a row
// action.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) URLFn(fn func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.URLStr, fn)
	return mar
}

// OpenInNewTab opens a link action's URL (URL, URLFn) in a new tab.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) OpenInNewTab(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.NewTabBool, len(on) == 0 || on[0])
	return mar
}

// Priority keeps a panel header action (panel.NewHeaderAction) in sight. In
// the modern sidebar it becomes an entry above the user menu, its icon in the
// collapsed sidebar and its label (or, without one, its tooltip) beside the
// icon while the sidebar is open, instead of a control in the sidebar's
// bottom row. Give it an icon. In the top bar it is the last to go into the
// "More" menu when the bar's controls don't all fit, as on a phone. Actions
// anywhere else ignore it.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Priority(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.priority = len(on) == 0 || on[0]
	return mar
}

// IsPriority reports whether Priority keeps the action in sight.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) IsPriority() bool {
	return mar.priority
}

// Style allows you to supply a config.ButtonStyle to the button instead of using Ghost, or Link, or Primary, etc.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Style(style config.ButtonStyle) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

// StyleFn is a callback alias for Style
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) StyleFn(style func(ctx ButtonContext) (config.ButtonStyle, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

// Small sets the button size to Small.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Small() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeSmall)
	return mar
}

// Medium sets the button size to Medium.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Medium() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeMedium)
	return mar
}

// Large sets the button size to Large.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Large() *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, config.ButtonSizeLarge)
	return mar
}

// Size allows you to supply a config.ButtonSize to the button instead of using Small, Medium, Large, etc.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Size(size config.ButtonSize) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

// SizeFn is a callback alias for Size
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) SizeFn(size func(ctx ButtonContext) (config.ButtonSize, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

// Attributes allows you to directly set html attributes on the button itself.
// They win over the attributes Iridium sets to run the action (hx-post,
// hx-swap, a link's target and the like), so you can change where it posts or
// where its response goes; yours replaces Iridium's also when either is bound
// through Alpine (:hx-post). A class joins the button's own classes.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Attributes(attributes templ.Attributes) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, map[string]any(attributes))
	return mar
}

// AttributesFn is a callback alias for Attributes
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) AttributesFn(attributes func(ctx ButtonContext) (templ.Attributes, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, tools.MapFn(attributes, func(attributes templ.Attributes) map[string]any { return attributes }))
	return mar
}

// RequiresConfirmation will display a window asking the user to confirm before sending the action's network request to the server.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) RequiresConfirmation(on ...bool) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, len(on) == 0 || on[0])
	return mar
}

// RequiresConfirmationFn is callback alias for RequiresConfirmation
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) RequiresConfirmationFn(requiresConfirmation func(ctx ButtonContext) (bool, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

// ConfirmationMessage defines the message/description of a confirmation modal when using RequiresConfirmation.
// Without one, a bulk action's says how many rows are selected.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationMessage(message string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// ConfirmationMessageFn is a callback alias for ConfirmationMessage
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationMessageFn(message func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// ConfirmationTitle defines the title of a confirmation modal when using RequiresConfirmation.
// Without one, it asks the action's label: "Delete?".
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationTitle(title string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationTitleFn is a callback alias for ConfirmationTitle
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationTitleFn(title func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationButtonLabel sets the label of a confirmation modal's confirm button when using RequiresConfirmation.
// Without one, it is the action's label.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationButtonLabel(label string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationButtonLabelStr, label)
	return mar
}

// ConfirmationButtonLabelFn is a callback alias for ConfirmationButtonLabel
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ConfirmationButtonLabelFn(label func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationButtonLabelStr, label)
	return mar
}

// ModalTitle sets the title rendered above the form when this action opens
// a modal sub-form (see ModalForm).
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalTitle(title string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalTitle = title
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalDescription sets the descriptive subtitle rendered under the modal
// title. See ModalTitle for resolution-time behaviour.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalDescription(description string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalDescription = description
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSubmitLabel sets the text on the submit button of the form
// rendered inside this action's modal. Routes onto the form's
// SubmitLabelStr (a generic form concern) rather than onto the modal
// header - see net.SubmitLabelConfigurable for the rationale.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSubmitLabel(label string) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalSubmitLabel = label
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalTitleFn is the per-request variant of ModalTitle: fn gets the context
// the action's other callbacks get, each time its modal form is served.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalTitleFn(fn func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalTitleFn = fn
	return mar
}

// ModalDescriptionFn is the per-request variant of ModalDescription.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalDescriptionFn(fn func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalDescriptionFn = fn
	return mar
}

// ModalSubmitLabelFn is the per-request variant of ModalSubmitLabel.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSubmitLabelFn(fn func(ctx ButtonContext) (string, error)) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalSubmitLabelFn = fn
	return mar
}

// hasModalTextFns reports whether the modal's text is worked out per request.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) hasModalTextFns() bool {
	return mar.modalTitleFn != nil || mar.modalDescriptionFn != nil || mar.modalSubmitLabelFn != nil
}

// withModalChrome returns r carrying the modal text worked out for ctx, which
// the modal form reads when it renders.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) withModalChrome(r *http.Request, ctx RoutingContext) *http.Request {
	buttonCtx, ok := buttonContextFor[RoutingContext, ButtonContext, T](ctx)
	if !ok {
		logger.Error("action %q: cannot build its button context to work out its modal's text", mar.GetName())
		return r
	}
	var chrome net.ModalChrome
	// A callback that fails here fails the request: refuseRequests answers
	// with its error and serves no modal.
	if mar.modalTitleFn != nil {
		title := tools.Call(buttonCtx, "ModalTitleFn", mar.modalTitleFn)
		chrome.Title = &title
	}
	if mar.modalDescriptionFn != nil {
		description := tools.Call(buttonCtx, "ModalDescriptionFn", mar.modalDescriptionFn)
		chrome.Description = &description
	}
	if mar.modalSubmitLabelFn != nil {
		label := tools.Call(buttonCtx, "ModalSubmitLabelFn", mar.modalSubmitLabelFn)
		chrome.SubmitLabel = &label
	}
	return net.WithModalChrome(r, chrome)
}

// ModalSize sets the rendered width of the modal when using a ModalForm.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSize(size config.ModalSize) *ActionResolvable[RoutingContext, ButtonContext, T] {
	mar.modalSize = size
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSM sets the size of the modal to be small.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalSM() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize(config.ModalSizeSmall)
}

// ModalMD sets the size of the modal to be medium.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalMD() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize(config.ModalSizeMedium)
}

// ModalLG sets the size of the modal to be large.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalLG() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize(config.ModalSizeLarge)
}

// ModalXL sets the size of the modal to be extra-large.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalXL() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize(config.ModalSizeXLarge)
}

// ModalFull sets the size of the modal to be full-width.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalFull() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return mar.ModalSize(config.ModalSizeFull)
}

// ModalForm registers a form to render inside a modal when this action's
// button is clicked. The form is registered as a sub-actionable under the
// action's slug. The action button owns the HTMX request attributes so
// callers can compose the request with attributes such as hx-include.
//
// From a record (a table row, a record page), a form with a driver loads the
// record with that ID. A form for another model has to set its Operation:
// "create" to add a new record, "edit" when both structs are the same record.
// Without one the app doesn't start.
//
// The ids of the form's fields start with the action's slug
// ("edit-FirstName"), so they differ from those of a form on the page behind.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) ModalForm(definition net.ModalFormDefinition) *ActionResolvable[RoutingContext, ButtonContext, T] {
	f := definition.NewModalFormRegisterable()
	if form, ok := f.(interface{ SharePage(string) }); ok {
		form.SharePage(mar.GetSlug())
	}

	// Capture the action's slug so the resolver can build a correct
	// modal request URL even if the user didn't also call Callback(). Without
	// this, ActionRouting.SlugStr stays empty and the request URL ends up
	// pointing at the panel root + "/modal/form"
	mar.Actionable.RegisterFrom(slugRoute, mar.registrationRoute(), mar.registerSlug)

	// The form's routes and its fields' actions answer to the action's Authorize,
	// Hidden and Disabled on every request, as the callback route does.
	mar.modalFieldActions = traits.NewActionable().SubActionable(f.GetActionable())
	mar.Registerable = f
	mar.Actionable.RegisterFrom(modalRoute, mar.registrationRoute("modal"), mar.registerModal)
	mar.applyModalChromeIfRegistered()
	return mar
}

// registerSlug points the action's buttons at its route.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) registerSlug(route string, _ wrapper.IMux) {
	mar.useRoute(route)
}

// registerModal registers the modal form's routes and its fields' actions
// behind the action's guard.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) registerModal(route string, mux wrapper.IMux) {
	if form, ok := mar.Registerable.(interface{ SetRecordParam(string) }); ok {
		form.SetRecordParam(mar.RecordParamStr)
	}
	requireFormOperation(mar.GetName(), route, reflect.TypeFor[T](), mar.Registerable)
	guarded := mux.WithMiddleware(mar.refuseRequests(strings.TrimSuffix(route, "/modal")))
	traits.NewActionable().PrefixedSubActionable(route, mar.modalFieldActions).Execute(guarded)
	mar.Registerable.SetSlug(route)
	mar.Registerable.RegisterRoutes(guarded)
}

// requireFormOperation panics when the form would load a record of its own model
// by the ID of one of the action's. "Add comment" on a post would open, and save
// over, the comment with the post's ID. A form over another struct of the same
// table is fine, but only its author can tell the two apart.
func requireFormOperation(name, route string, actionModel reflect.Type, registerable net.NetRegisterable) {
	loader, ok := registerable.(net.RecordLoader)
	if !ok || actionModel.Kind() == reflect.Interface {
		return
	}
	formModel, param, undecided := loader.LoadsRecordByDefault()
	if !undecided || formModel == actionModel || !strings.Contains(route, "{"+param+"}") {
		return
	}
	panic(fmt.Sprintf(
		"action %[1]q opens a form for %[2]s from a record of %[3]s, and the form sets no operation: it would load, and save over, "+
			"the %[2]s that has the ID of the %[3]s. Set Operation(\"create\") on the form to add a new %[2]s, "+
			"or Operation(\"edit\") if both structs are the same record",
		name, formModel, actionModel))
}

// applyModalChromeIfRegistered forwards the currently-stashed modal
// title / description / submit-label / size onto the registered form.
// Called any time one of those values (or the form itself) is set, so
// callers can supply them in any order.
//
// Title and description go through net.ModalConfigurable. Submit label
// goes through net.SubmitLabelConfigurable independently - they're
// separate interfaces because submit-label isn't modal-specific (any
// form may want a custom button label).
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) applyModalChromeIfRegistered() {
	if mar.Registerable == nil {
		return
	}
	if cfg, ok := mar.Registerable.(net.ModalConfigurable); ok {
		cfg.WithModalChrome(mar.modalTitle, mar.modalDescription)
	}
	if cfg, ok := mar.Registerable.(net.ModalSizeConfigurable); ok {
		cfg.SetModalSize(mar.modalSize)
	}
	if cfg, ok := mar.Registerable.(net.SubmitLabelConfigurable); ok {
		cfg.SetSubmitLabel(mar.modalSubmitLabel)
	}
}

// Copy is a deep copy of the ActionResolvable. Not for end user use.
//
// The copy's routes run against the copy: its callback and modal routes check
// the copy's Authorize, Hidden and Disabled, so tightening a copy guards the routes
// it registers.
//
// Registerable (the modal form) is shared with the original: what the
// resolver needs at render time is just "Registerable != nil" so the button
// picks up its modal HTMX attributes. Without this field on the copy,
// RowClickAction's per-row Copy().Resolve(...) would silently strip those
// attributes and the modal would never open.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) Copy() IActionResolvable[T] {
	c := mar.copyFields()
	c.rebindRoutes()
	return c
}

// copyFields copies the action's fields. Its routes still run against the
// original until rebindRoutes is called on the copy at its final address.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) copyFields() *ActionResolvable[RoutingContext, ButtonContext, T] {
	return &ActionResolvable[RoutingContext, ButtonContext, T]{
		Actionable:         mar.Actionable.DeepCopy(),
		ActionRouting:      *mar.ActionRouting.DeepCopy(),
		ButtonObj:          *mar.ButtonObj.Copy(),
		routeprefix:        mar.routeprefix,
		SlugResolver:       mar.SlugResolver,
		ModelDriver:        mar.ModelDriver,
		RecordParamStr:     mar.RecordParamStr,
		Resolver:           mar.Resolver,
		Registerable:       mar.Registerable,
		modalTitle:         mar.modalTitle,
		modalDescription:   mar.modalDescription,
		modalSubmitLabel:   mar.modalSubmitLabel,
		modalTitleFn:       mar.modalTitleFn,
		modalDescriptionFn: mar.modalDescriptionFn,
		modalSubmitLabelFn: mar.modalSubmitLabelFn,
		modalSize:          mar.modalSize,
		callbackRegistered: mar.callbackRegistered,
		URLStr:             mar.URLStr,
		NewTabBool:         mar.NewTabBool,
		parentAccess:       mar.parentAccess,
		menuDisabled:       mar.menuDisabled,
		modalFieldActions:  mar.modalFieldActions,
		priority:           mar.priority,
	}
}

// rebindRoutes points the routes the action registered on its Actionable at
// mar, so a copy's routes check the copy rather than the original.
func (mar *ActionResolvable[RoutingContext, ButtonContext, T]) rebindRoutes() {
	mar.Actionable.Rebind(callbackRoute, mar.registerCallback)
	mar.Actionable.Rebind(slugRoute, mar.registerSlug)
	mar.Actionable.Rebind(modalRoute, mar.registerModal)
}
