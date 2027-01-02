package pages

import (
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

// headerActionsRoutes names the routes a page's HeaderActions adds, so that
// replacing the actions drops the routes of those it replaced.
const headerActionsRoutes = "page/header-actions"

// PanelPageResolvable is what every panel page has in common. It is keyed by
// the page's context type, not its model, so every page shares its code.
type PanelPageResolvable[PageContext ctxbase.CustomContext] struct {
	*PanelNavElement
	*PanelPageTab
	Carrier             *traits.Actionable
	TitleStr            tools.Resolvable[PageContext, string]
	DescriptionStr      tools.Resolvable[PageContext, string]
	HeaderActionsArr    []actions.IHeaderAction
	HeaderWidgetsArr    []widget.IWidgetResolvable
	FooterWidgetsArr    []widget.IWidgetResolvable
	HeaderColumnsMap    tools.Resolvable[PageContext, map[string]int]
	FooterColumnsMap    tools.Resolvable[PageContext, map[string]int]
	ContentSizeEnum     tools.Resolvable[PageContext, enum.PageSize]
	VerticalPaddingStr  tools.Resolvable[PageContext, enum.PageVerticalPadding]
	AttributesObj       templ.Attributes
	HeaderAttributesObj templ.Attributes
	HeaderComponentsArr []templ.Component
	SubPages            []IPanelPage
	NestedPageGroups    []NestedPageGroup

	// WidgetsOneAtATimeBool resolves the widgets in turn, rather than at the
	// same time.
	WidgetsOneAtATimeBool bool

	// carrierRoutes and widgetSlugs keep the routes the page was built with,
	// so compiling and registering it again (in a second panel) starts from
	// them instead of nesting them twice.
	carrierRoutes *traits.Actionable
	widgetSlugs   []string
}

func (ppr *PanelPageResolvable[PageContext]) GetSlug() string {
	return ppr.PanelNavElement.GetSlug()
}

// URL resolves this page's compiled route for a request. Explicit values
// override inherited path parameters, which is useful for previous/next links.
// The route is relative to the panel: join it to ctx.PanelPath() for a link.
func (ppr *PanelPageResolvable[PageContext]) URL(r *http.Request, values ...routes.Value) (string, error) {
	return routes.Resolve(ppr.GetSlug(), r, values...)
}

func (ppr *PanelPageResolvable[PageContext]) IsPanelGroupChild() {}

// pageAccess is the middleware of a page's Authorize check: a request the
// check denies is answered with its denial (auth.Response.Refuse), as an
// action's is. A check that returns an error fails the request, as any
// builder callback's does (see callbackerr): it is answered with the error,
// and never let through.
func pageAccess[C ctxbase.CustomContext](newContext func(w http.ResponseWriter, r *http.Request) C, check func(ctx C) (auth.Response, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = callbackerr.Request(r)
			if !admit(w, r, newContext(w, r), check) {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// admit runs check for ctx, r's context, and answers r when it doesn't let
// the request through: with the error of a check that failed (or of a
// callback that failed the request before it), or with the denial. r must
// record callback errors (callbackerr.Request). It reports whether the
// request may go on.
func admit[C ctxbase.CustomContext](w http.ResponseWriter, r *http.Request, ctx C, check func(ctx C) (auth.Response, error)) bool {
	// Call answers a check that fails, or that a failure before it skips,
	// with the zero Response, which denies.
	access := tools.Call(ctx, "Authorize", check)
	if failed := callbackerr.Err(r.Context()); failed != nil {
		report.Failed(r, "access check", failed)
		coreNet.DropHandlerHeaders(w.Header())
		i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(failed), coreNet.ErrorStatus(failed))
		return false
	}
	if !access.Allowed {
		access.Refuse(w, r)
		return false
	}
	return true
}

// panelPageContext is the context a page's Authorize check takes.
func panelPageContext(w http.ResponseWriter, r *http.Request) *ctxpanel.PanelPage {
	return ctxpanel.NewPanelPageContext(r, w)
}

// authorizeCheck is the check Authorize was given, which must not be nil.
func authorizeCheck[C any](fn func(ctx C) (auth.Response, error)) func(ctx C) (auth.Response, error) {
	if fn == nil {
		panic("pages: Authorize needs a check")
	}
	return fn
}

func NewPanelPage[PageContext ctxbase.CustomContext](name string, slug string, actionable *traits.Actionable) *PanelPageResolvable[PageContext] {
	registerPanelPageResolvers[PageContext]()
	slug = routes.Slugify(slug)
	a := traits.NewActionable()
	a.PrefixedSubActionable(slug, actionable)
	return &PanelPageResolvable[PageContext]{
		PanelNavElement:     NewPanelNavElement(name, slug),
		PanelPageTab:        NewPanelPageTab(name),
		Carrier:             a,
		VerticalPaddingStr:  tools.Resolvable[PageContext, enum.PageVerticalPadding]{IsStatic: true, StaticValue: enum.PageVerticalPaddingDefault},
		AttributesObj:       templ.Attributes{},
		HeaderAttributesObj: templ.Attributes{},
		HeaderComponentsArr: []templ.Component{},
	}
}

func (ppr *PanelPageResolvable[PageContext]) GetHeaderWidgets() []widget.IWidgetResolvable {
	return ppr.HeaderWidgetsArr
}
func (ppr *PanelPageResolvable[PageContext]) GetFooterWidgets() []widget.IWidgetResolvable {
	return ppr.FooterWidgetsArr
}

func (ppr *PanelPageResolvable[PageContext]) GetCarrier() *traits.Actionable {
	return ppr.Carrier
}

func (ppr *PanelPageResolvable[PageContext]) setSubPages(pages []IPanelPage) {
	ppr.SubPages = pages
	ppr.NavigationChildren = make([]IPanelNavElement, 0, len(pages))
	for _, child := range pages {
		ppr.NavigationChildren = append(ppr.NavigationChildren, child)
	}
	ppr.shareTabsWithSubPages(pages)
}

func (ppr *PanelPageResolvable[PageContext]) addNestedPages(segment string, pages []IPanelPage) {
	segment = strings.Trim(routes.Slugify(segment), "/")
	if segment == "" || strings.ContainsAny(segment, "{}") {
		panic("nested page segment must be a non-empty static path segment")
	}
	ppr.NestedPageGroups = append(ppr.NestedPageGroups, NestedPageGroup{
		Segment: segment,
		Pages:   pages,
	})
}

// shareTabsWithSubPages publishes the tab list (parent + each sub-page) onto
// the parent and every sub-page so they all render the same tab strip. Called
// by the SubPages(...) setters on each panel page variant.
func (ppr *PanelPageResolvable[PageContext]) shareTabsWithSubPages(pages []IPanelPage) {
	if len(pages) == 0 {
		ppr.PanelPageTab.SetPageTabs(nil)
		return
	}
	tabs := make([]IPanelPageTab, 0, len(pages)+1)
	tabs = append(tabs, ppr)
	for _, p := range pages {
		tabs = append(tabs, p)
	}
	ppr.PanelPageTab.SetPageTabs(tabs)
	for _, p := range pages {
		p.SetPageTabs(tabs)
	}
}

// RegisterCarrier registers the nested actions that were carried up via the
// Actionable trait (e.g. header actions). The carrier's route segments already
// include this page's slug, so it must be executed on the page's parent-scoped
// mux — NOT a mux already prefixed with this page's own slug, or the slug would
// appear twice in the route.
func (ppr *PanelPageResolvable[PageContext]) RegisterCarrier(mux wrapper.IMux) {
	ppr.Carrier.Execute(mux)
}

// RegisterWidgets registers this page's header/footer widgets, nesting each
// widget's routes under the page's own (fully composed) slug. Because a widget
// renders its client URL from the same slug it registers under, baking the page
// slug into the widget slug keeps server route and client URL in sync and
// prevents slug collisions between sibling sub-pages (e.g. two sub-pages each
// with a widget "events" become /a/events and /b/events). It returns the
// widgets' slugs by the names they were given.
func (ppr *PanelPageResolvable[PageContext]) RegisterWidgets(mux wrapper.IMux, pageSlug string) map[string]string {
	// A page mounted at the panel root has slug "/", which would otherwise
	// compose "//widget" — an unclean pattern net/http refuses to register.
	pageSlug = strings.TrimSuffix(pageSlug, "/")
	widgets := make([]widget.IWidgetResolvable, 0, len(ppr.HeaderWidgetsArr)+len(ppr.FooterWidgetsArr))
	widgets = append(append(widgets, ppr.HeaderWidgetsArr...), ppr.FooterWidgetsArr...)
	if len(ppr.widgetSlugs) != len(widgets) {
		ppr.widgetSlugs = make([]string, len(widgets))
		for i, w := range widgets {
			ppr.widgetSlugs[i] = w.GetSlug()
		}
	}

	slugs := make(map[string]string, len(widgets))
	registered := make([]widget.IWidgetResolvable, 0, len(widgets))
	for i, w := range widgets {
		// A widget listed twice on the page has one set of routes.
		if slices.ContainsFunc(registered, func(r widget.IWidgetResolvable) bool { return sameWidget(r, w) }) {
			continue
		}
		registered = append(registered, w)
		w.SetSlug(pageSlug + ppr.widgetSlugs[i])
		slugs[strings.Trim(ppr.widgetSlugs[i], "/")] = w.GetSlug()
		// A hidden widget is left off the page, and its routes refuse the
		// request too.
		widget.Register(mux, w)
	}
	return slugs
}

// nameWidgetRecord tells the form widgets of a record page that param names the
// page's record, one of model.
func nameWidgetRecord(model reflect.Type, param string, widgets []widget.IWidgetResolvable) {
	for _, w := range widgets {
		if form, ok := w.(interface {
			UsePageRecord(model reflect.Type, param string)
		}); ok {
			form.UsePageRecord(model, param)
		}
	}
}

// sameWidget reports whether a and b are the same widget object.
func sameWidget(a, b widget.IWidgetResolvable) bool {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	return va.Kind() == reflect.Pointer && va.Type() == vb.Type() && va.Pointer() == vb.Pointer()
}

// prefixCarrier nests the page's carried actions under parent, starting from
// the routes the page was built with each time.
func (ppr *PanelPageResolvable[PageContext]) prefixCarrier(parent string) {
	if ppr.Carrier == nil {
		return
	}
	if ppr.carrierRoutes == nil {
		ppr.carrierRoutes = ppr.Carrier.DeepCopy()
	}
	compiled := ppr.carrierRoutes.DeepCopy()
	if parent != "" {
		compiled.Prefix(parent)
	}
	*ppr.Carrier = *compiled
}

func (cpp *PanelPageResolvable[PageContext]) GetSubPages() []IPanelPage {
	return cpp.SubPages
}

func (cpp *PanelPageResolvable[PageContext]) GetNestedPageGroups() []NestedPageGroup {
	return cpp.NestedPageGroups
}

func (cpp *PanelPageResolvable[PageContext]) compileChildren(parent string) {
	for _, child := range cpp.SubPages {
		child.CompileRoute(parent)
	}
	for _, group := range cpp.NestedPageGroups {
		groupParent := routes.Join(parent, group.Segment)
		for _, child := range group.Pages {
			child.CompileRoute(groupParent)
		}
	}
}

// registerChildren registers the page's sub-pages and nested pages beneath
// the page's middleware and checks (mux). In a panel, each child gets the
// tier its own SkipAuth and SkipPanel ask for, not the page's.
func (cpp *PanelPageResolvable[PageContext]) registerChildren(mux wrapper.IMux) {
	for _, child := range cpp.SubPages {
		child.RegisterRoutes(wrapper.ChildMux(mux, child))
	}
	for _, group := range cpp.NestedPageGroups {
		for _, child := range group.Pages {
			child.RegisterRoutes(wrapper.ChildMux(mux, child))
		}
	}
}

// Resolve will resolve the panelpageresolvable to its concrete form including all resolvable components like widgets and actions.
func (ppr *PanelPageResolvable[PageContext]) Resolve(ctx PageContext) *PanelPageConcrete {
	return registry.MustResolveConcreteWithContext[*PanelPageResolvable[PageContext], *PanelPageConcrete, PageContext](
		ctx, resolvers.BasePanelPageResolver, ppr,
	)
}

type PanelPageConcrete struct {
	TitleStr            string
	DescriptionStr      string
	HeaderActionsArr    []actions.IActionConcrete
	HeaderWidgetsArr    []widget.IWidgetConcrete
	FooterWidgetsArr    []widget.IWidgetConcrete
	HeaderColumnsMap    map[string]int
	FooterColumnsMap    map[string]int
	ContentSizeEnum     enum.PageSize
	VerticalPaddingStr  enum.PageVerticalPadding
	AttributesObj       templ.Attributes
	HeaderAttributesObj templ.Attributes
	HeaderComponentsArr []templ.Component
	PageTabsArr         []PageTabConcrete
}
