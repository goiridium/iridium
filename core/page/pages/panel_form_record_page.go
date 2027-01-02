package pages

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/internal/recordlookup"
	"github.com/goiridium/iridium/core/logger"
	coreNet "github.com/goiridium/iridium/core/net"
	util2 "github.com/goiridium/iridium/core/page/util"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/wrapper"
)

type panelFormRecordPageContext[T core.Model] = *ctxpanel.PanelPageRecord[T]

type PanelFormRecordPage[T core.Model] struct {
	*FormPage[T]
	*PanelPageResolvable[panelFormRecordPageContext[T]]
	Driver         driver.Resolvable[*ctxdriver.Resolve, T]
	RecordParamStr string
}

func NewPanelFormRecordPage[T core.Model](name string, slug string, f *form.FormDefinitionResolvable[T]) *PanelFormRecordPage[T] {
	registerFormRecordPageResolvers[T]()
	slug = routes.Slugify(slug)
	dd := f.ModelDriver
	// if dd.Resolver == nil || dd.StaticValue == nil {
	//	logger.Assert("You can not create a new panel form record page without a model driver attached to the form.")
	// }
	if !strings.Contains(slug, "{id}") {
		logger.Assert("You can not create a new panel form record page without a {id} route parameter. Did you mean FormPage instead?.")
	}
	pfrp := &PanelFormRecordPage[T]{
		FormPage:            NewStandaloneFormPage[T](name, slug, f),
		PanelPageResolvable: NewPanelPage[*ctxpanel.PanelPageRecord[T]](name, slug, f.Actionable),
		Driver:              dd,
		RecordParamStr:      "id",
	}
	// Make pages with route parameters invisible in the sidebar.
	tools.SetFieldValue(&pfrp.NavigationVisibleBool, false)
	return pfrp
}

func (ptp *PanelFormRecordPage[T]) RegisterRoutes(mux wrapper.IMux) {
	scopedMux := ptp.GetPageMux(mux)

	form.RegisterRoutes[T](ptp.Form, scopedMux)
	ptp.BasePage.RegisterRoutes(mux, ptp.GetComponent)
	ptp.WidgetSlugs = ptp.RegisterWidgets(scopedMux, ptp.SlugStr)
	ptp.registerChildren(scopedMux)
	ptp.RegisterCarrier(scopedMux)
}

func (pfp *PanelFormRecordPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return registry.ResolveComponentFromResolvableWithRequest[*PanelFormRecordPage[T], *PanelPageInstance, *ctxpanel.PanelPageRecord[T]](
		w, r, resolvers.RecordFormPanelPageResolver, viewname.PanelPage, pfp,
	)
}

// Authorize guards the page and everything registered beneath it with a
// check that sees the page's record: a request fn denies is answered with
// the denial, 403 unless it says otherwise (auth.DenyAsNotFound, for a
// record the user mustn't know exists, or auth.DenyWithStatus), and with its
// message. Each call adds a check: a request must pass every one. A check
// that returns an error fails the request, which is answered with the error
// and never let through.
func (fp *PanelFormRecordPage[T]) Authorize(fn func(ctx *ctxpanel.PanelPageRecord[T]) (auth.Response, error)) *PanelFormRecordPage[T] {
	fn = authorizeCheck(fn)
	// A sidebar request has no record to authorize. Keep record-aware access
	// checks on the route middleware instead of invoking fn with a nil model
	// while resolving navigation metadata.
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				r = callbackerr.Request(r)
				dCtx := ctxdriver.NewResolveContext(w, r)
				dr, err := fp.Driver.Resolve(dCtx)
				if err != nil {
					report.Failed(r, "record page's driver", err)
					i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
					return
				}
				model, _, err := driver.GetModelFromRequest[T](r, fp.RecordParamStr, dr)
				if err == nil && model == nil {
					err = &driver.RecordLookupError{Param: fp.RecordParamStr, Err: errors.New("route value is missing")}
				}
				if err != nil {
					recordlookup.Log("record page", err)
					report.Failed(r, "record page's record lookup", err)
					i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
					return
				}

				ctx := ctxpanel.NewPanelPageRecordContext[T](r, w, model)
				ctx.RecordParamStr = fp.RecordParamStr
				if !admit(w, r, ctx, fn) {
					return
				}
				next.ServeHTTP(w, r)
			},
		)
	})
	return fp
}

func (ptp *PanelFormRecordPage[T]) Slug(slug string) {
	ptp.FormPage.Slug(slug)
	ptp.NavigationSlugStr = ptp.BasePage.SlugStr
}

// Route overrides the conventional record route generated from the page name.
func (ptp *PanelFormRecordPage[T]) Route(pattern string) *PanelFormRecordPage[T] {
	ptp.Slug(pattern)
	return ptp
}

// RecordParam names the route parameter that identifies this page's record.
// The conventional {id} placeholder is rewritten automatically.
func (ptp *PanelFormRecordPage[T]) RecordParam(name string) *PanelFormRecordPage[T] {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, "{} /") {
		panic("record parameter must be a non-empty route parameter name")
	}
	oldPlaceholder := "{" + ptp.RecordParamStr + "}"
	newPlaceholder := "{" + name + "}"
	pattern := strings.Replace(ptp.BasePage.GetRoutePattern(), oldPlaceholder, newPlaceholder, 1)
	ptp.RecordParamStr = name
	ptp.Form.SetRecordParam(name)
	ptp.Slug(pattern)
	return ptp
}

// GetRecordParam returns the route parameter used to identify this page's
// backing record.
func (ptp *PanelFormRecordPage[T]) GetRecordParam() string {
	return ptp.RecordParamStr
}

// CompileRoute mounts this page and its descendants beneath parent.
func (ptp *PanelFormRecordPage[T]) CompileRoute(parent string) {
	pattern := ptp.BasePage.GetRoutePattern()
	if !strings.Contains(pattern, "{"+ptp.RecordParamStr+"}") {
		panic(fmt.Sprintf("record page route %q must contain {%s}", pattern, ptp.RecordParamStr))
	}
	fullRoute := ptp.BasePage.CompileRoute(parent)
	ptp.Form.SetSlug(fullRoute)
	ptp.NavigationSlugStr = fullRoute
	ptp.prefixCarrier(parent)
	ptp.configureRecordActions()
	ptp.compileChildren(fullRoute)
}

// configureRecordActions tells the page's header actions, and its form widgets
// for the page's model, which route value names the page's record.
func (ptp *PanelFormRecordPage[T]) configureRecordActions() {
	for _, action := range ptp.HeaderActionsArr {
		if configurable, ok := action.(interface{ SetRecordParam(string) }); ok {
			configurable.SetRecordParam(ptp.RecordParamStr)
		}
	}
	nameWidgetRecord(reflect.TypeFor[T](), ptp.RecordParamStr, ptp.HeaderWidgetsArr)
	nameWidgetRecord(reflect.TypeFor[T](), ptp.RecordParamStr, ptp.FooterWidgetsArr)
}

// Operation tags the form with one of the FormOperation values
// (Create / Edit / View). See more in the form.Operation function.
func (ptp *PanelFormRecordPage[T]) Operation(operation string) *PanelFormRecordPage[T] {
	ptp.FormPage.Form.FormDefinition.Operation(operation)
	return ptp
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Title sets the title of the page.
func (cpp *PanelFormRecordPage[T]) Title(value string) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, value)
	return cpp
}

// TitleFn is a callback alias for Title.
func (cpp *PanelFormRecordPage[T]) TitleFn(fn func(ctx *ctxpanel.PanelPageRecord[T]) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.TitleStr, fn)
	return cpp
}

// Description sets the description of the page.
func (cpp *PanelFormRecordPage[T]) Description(value string) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, value)
	return cpp
}

// DescriptionFn is a callback alias for Description.
func (cpp *PanelFormRecordPage[T]) DescriptionFn(fn func(ctx *ctxpanel.PanelPageRecord[T]) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.DescriptionStr, fn)
	return cpp
}

// Attributes adds attributes to the native panel-page root. A class joins the
// root's own classes.
func (cpp *PanelFormRecordPage[T]) Attributes(attributes templ.Attributes) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.AttributesObj = attributes
	return cpp
}

// HeaderAttributes adds attributes to the native panel-page header.
func (cpp *PanelFormRecordPage[T]) HeaderAttributes(attributes templ.Attributes) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.HeaderAttributesObj = attributes
	return cpp
}

// HeaderComponents renders components in the native page action area after
// the page's resolved header actions.
func (cpp *PanelFormRecordPage[T]) HeaderComponents(components ...templ.Component) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.HeaderComponentsArr = components
	return cpp
}

// HeaderWidgets accepts a list of widgets to be displayed in the header of the page.
func (cpp *PanelFormRecordPage[T]) HeaderWidgets(widgets ...widget.IWidgetResolvable) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.HeaderWidgetsArr = widgets
	return cpp
}

// FooterWidgets accepts a list of widgets to be displayed in the footer of the page (beneath the submit for a form page).
func (cpp *PanelFormRecordPage[T]) FooterWidgets(widgets ...widget.IWidgetResolvable) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.FooterWidgetsArr = widgets
	return cpp
}

// WidgetsOneAtATime loads the page's widgets in turn, in their order on the
// page. Without it they load at the same time, so that the page takes as long
// as its slowest widget: use it when their callbacks share something of the
// request that only one of them may use at once, such as a database
// transaction or a cache without a lock.
func (cpp *PanelFormRecordPage[T]) WidgetsOneAtATime(on ...bool) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.WidgetsOneAtATimeBool = len(on) == 0 || on[0]
	return cpp
}

// HeaderActions replaces the page's header actions, displayed on the right side of its header: pass them all in one call.
// An action without a driver of its own loads its record with the page form's.
func (cpp *PanelFormRecordPage[T]) HeaderActions(recordActions ...*actions.ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T]) *PanelFormRecordPage[T] {
	headerActions := make([]actions.IHeaderAction, 0, len(recordActions))
	cpp.PanelPageResolvable.Carrier.RemoveSource(headerActionsRoutes)
	for _, a := range recordActions {
		if !a.ModelDriver.IsSet() {
			a.SetDriver(driver.Dynamic[*ctxdriver.Resolve, T](func(ctx *ctxdriver.Resolve) (driver.IDriver[T], error) {
				return cpp.FormPage.Form.FormDefinition.ModelDriver.Resolve(ctx)
			}))
		}
		cpp.PanelPageResolvable.Carrier.PrefixedSubActionableFrom(headerActionsRoutes, util2.CleanSlug(cpp.SlugStr), a.GetActionable())
		headerActions = append(headerActions, a)
	}

	cpp.PanelPageResolvable.HeaderActionsArr = headerActions
	return cpp
}

// HeaderColumns sets a per-breakpoint grid column count for the page's header
// widgets so they render beside each other. Keys are breakpoint names ("xs",
// "sm", "md", "lg", "xl", "2xl"). Without it, header widgets stack vertically.
func (cpp *PanelFormRecordPage[T]) HeaderColumns(columns map[string]int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.HeaderColumnsMap, columns)
	return cpp
}

// HeaderColumnsFixed is shorthand for the same header column count at every breakpoint.
func (cpp *PanelFormRecordPage[T]) HeaderColumnsFixed(columns int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.HeaderColumnsMap, fieldutil.ColumnSpanFixed(columns))
	return cpp
}

// FooterColumns sets a per-breakpoint grid column count for the page's footer widgets.
func (cpp *PanelFormRecordPage[T]) FooterColumns(columns map[string]int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.FooterColumnsMap, columns)
	return cpp
}

// FooterColumnsFixed is shorthand for the same footer column count at every breakpoint.
func (cpp *PanelFormRecordPage[T]) FooterColumnsFixed(columns int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.FooterColumnsMap, fieldutil.ColumnSpanFixed(columns))
	return cpp
}

// NavLabel sets the page label in the sidebar.
func (cpp *PanelFormRecordPage[T]) NavLabel(value string) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationLabelStr, value)
	return cpp
}

// NavLabelFn is a callback alias for NavLabel. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (cpp *PanelFormRecordPage[T]) NavLabelFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationLabelStr, fn)
	return cpp
}

// NavTooltip shows supporting text when the navigation item is hovered.
func (cpp *PanelFormRecordPage[T]) NavTooltip(value string) *PanelFormRecordPage[T] {
	cpp.PanelNavElement.SetNavigationTooltip(value)
	return cpp
}

// NavTooltipFn is a callback alias for NavTooltip.
func (cpp *PanelFormRecordPage[T]) NavTooltipFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelNavElement.NavigationTooltipStr, fn)
	return cpp
}

// NavGroup sets the group of the page in the navigation bar.
func (cpp *PanelFormRecordPage[T]) NavGroup(value string) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationGroupStr, value)
	return cpp
}

// NavGroupFn is a callback alias for NavGroup.
func (cpp *PanelFormRecordPage[T]) NavGroupFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationGroupStr, fn)
	return cpp
}

// NavIcon sets the icon of the page in the navigation bar.
func (cpp *PanelFormRecordPage[T]) NavIcon(value *icon.Icon) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationIconObj, value)
	return cpp
}

// NavIconFn is a callback alias for NavIcon.
func (cpp *PanelFormRecordPage[T]) NavIconFn(fn func(ctx *ctxpanel.PanelPage) (*icon.Icon, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationIconObj, fn)
	return cpp
}

// NavOrder sets the order of the page in the navigation bar, relative to the other entries in the same group:
// lower first. Entries without one (DefaultOrder, 1000) keep the order they were registered in.
func (cpp *PanelFormRecordPage[T]) NavOrder(value int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationOrderInt, value)
	return cpp
}

// NavOrderFn is a callback alias for NavOrder.
func (cpp *PanelFormRecordPage[T]) NavOrderFn(fn func(ctx *ctxpanel.PanelPage) (int, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationOrderInt, fn)
	return cpp
}

// NavHidden will hide the following page from your navigation bar (the
// sidebar). It remains reachable and still appears in the page-tab strip;
// use TabHidden to hide it from the tabs instead.
func (cpp *PanelFormRecordPage[T]) NavHidden(on ...bool) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, len(on) > 0 && !on[0])
	return cpp
}

// NavHiddenFn is a callback alias for NavHidden. It is evaluated
// each time the navigation bar is (re)built for a request, so a page can hide
// itself per user. A page whose Authorize refuses the request is already left
// out (see NavShowDenied).
func (cpp *PanelFormRecordPage[T]) NavHiddenFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, tools.NotFn(fn))
	return cpp
}

// NavVisible explicitly shows this page in the sidebar. Visible is the
// default, so this is mainly useful to override a shared base page that hid it.
func (cpp *PanelFormRecordPage[T]) NavVisible(on ...bool) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, len(on) == 0 || on[0])
	return cpp
}

// NavVisibleFn is a callback alias for NavVisible, evaluated per request.
func (cpp *PanelFormRecordPage[T]) NavVisibleFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.NavigationVisibleBool, fn)
	return cpp
}

// NavShowDenied shows this page greyed out and not clickable in the
// sidebar and the page tabs when its Authorize refuses the request, where it
// would be left out. The panel's NavShowDenied does this for every page.
func (cpp *PanelFormRecordPage[T]) NavShowDenied(on ...bool) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.ShowDeniedNavigationBool = len(on) == 0 || on[0]
	return cpp
}

// TabLabel sets the label shown in the shared page-tab strip.
func (cpp *PanelFormRecordPage[T]) TabLabel(value string) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabLabelStr, value)
	return cpp
}

// TabLabelFn is a callback alias for TabLabel.
func (cpp *PanelFormRecordPage[T]) TabLabelFn(fn func(ctx *ctxpanel.PanelPage) (string, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabLabelStr, fn)
	return cpp
}

// TabIcon sets the icon shown in the shared page-tab strip.
func (cpp *PanelFormRecordPage[T]) TabIcon(value *icon.Icon) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabIconObj, value)
	return cpp
}

// TabIconFn is a callback alias for TabIcon.
func (cpp *PanelFormRecordPage[T]) TabIconFn(fn func(ctx *ctxpanel.PanelPage) (*icon.Icon, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabIconObj, fn)
	return cpp
}

// TabOrder sets the page's order among sibling page tabs: lower first. Tabs without one (DefaultOrder,
// 1000) keep the order they were registered in.
func (cpp *PanelFormRecordPage[T]) TabOrder(value int) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabOrderInt, value)
	return cpp
}

// TabOrderFn is a callback alias for TabOrder.
func (cpp *PanelFormRecordPage[T]) TabOrderFn(fn func(ctx *ctxpanel.PanelPage) (int, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabOrderInt, fn)
	return cpp
}

// TabHidden hides this page from the page-tab strip while leaving
// it in the sidebar (the inverse of NavHidden). Useful for a sub-page you
// want reachable from the side nav but not shown as a tab on its siblings.
func (cpp *PanelFormRecordPage[T]) TabHidden(on ...bool) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, len(on) > 0 && !on[0])
	return cpp
}

// TabHiddenFn is a callback alias for TabHidden.
func (cpp *PanelFormRecordPage[T]) TabHiddenFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, tools.NotFn(fn))
	return cpp
}

// TabVisible explicitly shows this page in the page-tab strip. Visible is
// the default, so this is mainly useful to override a shared base page that hid it.
func (cpp *PanelFormRecordPage[T]) TabVisible(on ...bool) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, len(on) == 0 || on[0])
	return cpp
}

// TabVisibleFn is a callback alias for TabVisible, evaluated per request.
func (cpp *PanelFormRecordPage[T]) TabVisibleFn(fn func(ctx *ctxpanel.PanelPage) (bool, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.PageTabVisibleBool, fn)
	return cpp
}

// TabShortcut sets the keyboard shortcut that opens this page from
// its shared page-tab strip.
func (cpp *PanelFormRecordPage[T]) TabShortcut(shortcut string) *PanelFormRecordPage[T] {
	cpp.PanelPageTab.SetPageTabShortcut(shortcut)
	return cpp
}

// TabShortcutHidden hides the shortcut badge from the tab label while
// keeping the keyboard shortcut active.
func (cpp *PanelFormRecordPage[T]) TabShortcutHidden(on ...bool) *PanelFormRecordPage[T] {
	cpp.PanelPageTab.HidePageTabShortcutBool = len(on) == 0 || on[0]
	return cpp
}

// SubPages groups pages that belong to the same resource. The pages share a
// tab strip and each route is composed beneath this page.
func (cpp *PanelFormRecordPage[T]) SubPages(pages ...IPanelPage) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.setSubPages(pages)
	return cpp
}

// NestedPages mounts child-resource pages beneath segment. Nested pages keep
// their own navigation and tabs, so relationship drill-downs remain isolated
// from the parent resource's SubPages.
func (cpp *PanelFormRecordPage[T]) NestedPages(segment string, pages ...IPanelPage) *PanelFormRecordPage[T] {
	cpp.PanelPageResolvable.addNestedPages(segment, pages)
	return cpp
}

// CustomRoutes allows passes you a mux allowing you to register routes under this page, with this page's middleware.
// This is useful for custom pages, or if you've included custom component on your page that need some sort of backend route form functionality.
func (cpp *PanelFormRecordPage[T]) CustomRoutes(fn func(mux wrapper.IMux)) *PanelFormRecordPage[T] {
	cpp.CustomRoutesFn = fn
	return cpp
}

// Middleware adds custom middleware applied to the page itself. Each call adds
// to the list: a second call runs after the first, never instead of it.
func (cpp *PanelFormRecordPage[T]) Middleware(middleware ...func(http.Handler) http.Handler) *PanelFormRecordPage[T] {
	cpp.MiddlewareArr = append(cpp.MiddlewareArr, middleware...)
	return cpp
}

// ContentSize determines the content size of the page, based on the supplied enum.PageSize
func (cpp *PanelFormRecordPage[T]) ContentSize(value enum.PageSize) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.ContentSizeEnum, value)
	return cpp
}

// ContentSizeFn is a callback alias for ContentSize
func (cpp *PanelFormRecordPage[T]) ContentSizeFn(fn func(ctx *ctxpanel.PanelPageRecord[T]) (enum.PageSize, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.ContentSizeEnum, fn)
	return cpp
}

// VerticalPadding controls the vertical spacing around and within the page.
func (cpp *PanelFormRecordPage[T]) VerticalPadding(value enum.PageVerticalPadding) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.VerticalPaddingStr, value)
	return cpp
}

// VerticalPaddingFn resolves the page's vertical spacing per request.
func (cpp *PanelFormRecordPage[T]) VerticalPaddingFn(fn func(ctx *ctxpanel.PanelPageRecord[T]) (enum.PageVerticalPadding, error)) *PanelFormRecordPage[T] {
	tools.SetFieldValue(&cpp.PanelPageResolvable.VerticalPaddingStr, fn)
	return cpp
}

// CompactVerticalPadding reduces the vertical spacing around and within the page.
func (cpp *PanelFormRecordPage[T]) CompactVerticalPadding() *PanelFormRecordPage[T] {
	return cpp.VerticalPadding(enum.PageVerticalPaddingCompact)
}

// NoVerticalPadding removes the vertical spacing around and within the page.
func (cpp *PanelFormRecordPage[T]) NoVerticalPadding() *PanelFormRecordPage[T] {
	return cpp.VerticalPadding(enum.PageVerticalPaddingNone)
}

// SkipPanel, with SkipAuth, serves this page without the panel's
// PanelMiddleware too. On its own it has no effect: the auth middleware runs
// inside the panel middleware, so a page behind authentication gets both.
func (p *PanelFormRecordPage[T]) SkipPanel(on ...bool) *PanelFormRecordPage[T] {
	p.SkipPanelBool = len(on) == 0 || on[0]
	return p
}

// SkipAuth serves this page without the panel's AuthMiddleware (for example a
// login page). The panel's PanelMiddleware still applies unless SkipPanel is
// also set. The page's sub-pages and nested pages are behind authentication
// unless they skip it too.
func (p *PanelFormRecordPage[T]) SkipAuth(on ...bool) *PanelFormRecordPage[T] {
	p.SkipAuthBool = len(on) == 0 || on[0]
	return p
}

// END GENERATED METHODS
