package panel

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterPageResolvers[T core.Model]() {
	registerPageResolverOnce[*PanelPageResolvable[*ctxPanel.PanelPage, T]](func() {
		registerPageResolvers[T]()
	})
}

func registerPageResolvers[T core.Model]() {
	// Panel Form Record page
	{
		bootstrap.RegisterContextFactory[*PanelFormRecordPage[T], *ctxPanel.PanelPageRecord[T]](
			resolvers.RecordFormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormRecordPage[T]) (*ctxPanel.PanelPageRecord[T], error) {
				dCtx := ctxDriver.NewResolveContext(w, r)
				dr, err := v.Driver.Resolve(dCtx)
				if err != nil {
					return nil, err
				}
				if dr == nil {
					return nil, errors.New("record page requires a driver")
				}
				model, _, err := driver.GetModelFromRequest[T](r, v.RecordParamStr, dr)
				if err != nil {
					return nil, err
				}
				if model == nil {
					return nil, &driver.RecordLookupError{Param: v.RecordParamStr, Err: errors.New("route value is missing")}
				}
				return &ctxPanel.PanelPageRecord[T]{
					PanelPage: &ctxPanel.PanelPage{
						Context: context.NewContext(r, w),
					},
					Model:          model,
					RecordParamStr: v.RecordParamStr,
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormRecordPage[T], *PanelPageInstance, *ctxPanel.PanelPageRecord[T]](
			resolvers.RecordFormPanelPageResolver, func(ctx *ctxPanel.PanelPageRecord[T], v *PanelFormRecordPage[T]) (*PanelPageInstance, error) {
				formPageContent, err := v.FormPage.Form.ResolveComponentRaw(ctx.GetWriter(), ctx.GetRequest())
				if err != nil {
					return nil, fmt.Errorf("resolve record panel form component: %w", err)
				}

				panelPageConcrete := v.PanelPageResolvable.Resolve(ctx)
				return &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: &page.BasePageInstance{
						Name:       v.NameStr,
						Slug:       v.SlugStr,
						ContentObj: formPageContent,
					},
				}, nil
			},
		)
	}

	// Panel Form Page
	{
		bootstrap.RegisterContextFactory[*PanelFormPage[T], *ctxPanel.PanelPage](
			resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormPage[T]) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.FormPanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelFormPage[T]) (*PanelPageInstance, error) {
				formConcrete, err := v.FormPage.Form.ResolveConcreteRaw(ctx.GetWriter(), ctx.GetRequest())
				if err != nil {
					return nil, fmt.Errorf("resolve panel form concrete: %w", err)
				}

				var comp templ.Component
				if v.viewResolverFn != nil {
					comp, err = v.viewResolverFn(ctx.Writer, ctx.Request, formConcrete)
					if err != nil {
						return nil, err
					}
				} else {
					comp = formConcrete.Component()
				}
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:       v.NameStr,
						Slug:       v.SlugStr,
						ContentObj: comp,
					},
				}, nil
			},
		)
	}

	// Custom Panel Page
	{
		bootstrap.RegisterContextFactory[*CustomPanelPage, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *CustomPanelPage) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*CustomPanelPage, *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(ctx *ctxPanel.PanelPage, v *CustomPanelPage) (*PanelPageInstance, error) {
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:       v.NameStr,
						Slug:       v.SlugStr,
						ContentObj: v.ContentObj,
					},
				}, nil
			},
		)
	}

	// Table Panel Page
	{
		bootstrap.RegisterContextFactory[*PanelTablePage[T], *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelTablePage[T]) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelTablePage[T], *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelTablePage[T]) (*PanelPageInstance, error) {
				formPageContent := v.TablePage.TableResolvable.ResolveRaw(ctx.GetWriter(), ctx.GetRequest())
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:       v.TablePage.NameStr,
						Slug:       v.TablePage.BasePage.SlugStr,
						ContentObj: formPageContent,
					},
				}, nil
			},
		)
	}

	// Panel Page Resolvers
	{
		bootstrap.RegisterContextResolver[*PanelPageResolvable[*ctxPanel.PanelPage, T], *PanelPageConcrete, *ctxPanel.PanelPage](
			resolvers.BasePanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelPageResolvable[*ctxPanel.PanelPage, T]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*ctxPanel.PanelPage, T](ctx, v)
			},
		)

		bootstrap.RegisterContextResolver[*PanelPageResolvable[*ctxPanel.PanelPageRecord[T], T], *PanelPageConcrete, *ctxPanel.PanelPageRecord[T]](
			resolvers.BasePanelPageResolver, func(ctx *ctxPanel.PanelPageRecord[T], v *PanelPageResolvable[*ctxPanel.PanelPageRecord[T], T]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*ctxPanel.PanelPageRecord[T], T](ctx, v)
			},
		)
	}

}

func resolveBasePanelPage[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) (*PanelPageConcrete, error) {
	var headerActions = make([]actions.IActionConcrete, 0, len(v.HeaderActionsArr))
	for _, a := range v.HeaderActionsArr {
		headerActions = append(headerActions, a.Resolve(ctx))
	}

	var headerWidgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
	for _, wid := range v.HeaderWidgetsArr {
		headerWidgets = append(headerWidgets, wid.ResolveViaRequest(ctx.GetRequest(), ctx.GetWriter()))
	}
	var footerWidgets = make([]widget.IWidgetConcrete, 0, len(v.FooterWidgetsArr))
	for _, wid := range v.FooterWidgetsArr {
		footerWidgets = append(footerWidgets, wid.ResolveViaRequest(ctx.GetRequest(), ctx.GetWriter()))
	}

	headerColumns := v.HeaderColumnsMap.Get(ctx)
	footerColumns := v.FooterColumnsMap.Get(ctx)

	// When a widget grid is configured, constrain each widget's span against the
	// grid's column count (mirrors how form fields are constrained to the form
	// grid). This resolves SpanFull (empty) to the full width, defaults unset
	// spans to a single column, and clamps oversized spans.
	if len(headerColumns) > 0 {
		for _, wc := range headerWidgets {
			fieldUtil.ConstrainColumnSpans(headerColumns, wc)
		}
	}
	if len(footerColumns) > 0 {
		for _, wc := range footerWidgets {
			fieldUtil.ConstrainColumnSpans(footerColumns, wc)
		}
	}

	pageTabs, err := buildPageTabs(ctx, v.PanelPageTab.GetPageTabs())
	if err != nil {
		return nil, err
	}

	breadcrumbs, err := buildBreadcrumbs(ctx, v)
	if err != nil {
		return nil, err
	}

	return &PanelPageConcrete{
		TitleStr:            v.TitleStr.Get(ctx),
		DescriptionStr:      v.DescriptionStr.Get(ctx),
		HasBreadcrumbsBool:  v.HasBreadcrumbsBool.Get(ctx),
		BreadcrumbsArr:      breadcrumbs,
		HeaderActionsArr:    headerActions,
		HeaderWidgetsArr:    headerWidgets,
		FooterWidgetsArr:    footerWidgets,
		HeaderColumnsMap:    headerColumns,
		FooterColumnsMap:    footerColumns,
		ContentSizeEnum:     v.ContentSizeEnum.Get(ctx),
		VerticalPaddingStr:  v.VerticalPaddingStr.Get(ctx),
		AttributesObj:       v.AttributesObj,
		HeaderAttributesObj: v.HeaderAttributesObj,
		HeaderComponentsArr: v.HeaderComponentsArr,
		PageTabsArr:         pageTabs,
	}, nil
}

func buildPageTabs(ctx context.CustomContext, tabs []IPanel.IPanelPageTab) ([]PageTabConcrete, error) {
	if len(tabs) == 0 {
		return nil, nil
	}
	prefix := ctx.GetPanelPath()
	currentPath := ""
	if r := ctx.GetRequest(); r != nil && r.URL != nil {
		currentPath = prefix + r.URL.Path
	}
	ordered := sortPageTabs(tabs)

	out := make([]PageTabConcrete, 0, len(ordered))
	for _, tab := range ordered {
		// Allow a page to opt out of the tab strip while still being reachable
		// (e.g. shown only in the sidebar). See PageTabHidden.
		if !tab.IsPageTabVisible() {
			continue
		}
		resolved, err := routes.Resolve(tab.GetSlug(), ctx.GetRequest())
		if err != nil {
			return nil, err
		}
		url := prefix + resolved
		logger.Debug("currentPath %s, url %s", currentPath, url)
		out = append(out, PageTabConcrete{
			Name:         tab.GetPageTabLabel(),
			URL:          url,
			IconObj:      tab.GetPageTabIcon(),
			Shortcut:     tab.GetPageTabShortcut(),
			HideShortcut: tab.IsPageTabShortcutHidden(),
			IsActive:     currentPath == url,
		})
	}
	return out, nil
}

func sortPageTabs(tabs []IPanel.IPanelPageTab) []IPanel.IPanelPageTab {
	if len(tabs) < 2 {
		return append([]IPanel.IPanelPageTab(nil), tabs...)
	}

	// shareTabsWithSubPages always places the content-bearing parent first. Keep
	// that anchor stable while sorting the related sub-pages beneath it.
	orderedChildren := append([]IPanel.IPanelPageTab(nil), tabs[1:]...)
	sort.SliceStable(orderedChildren, func(i, j int) bool {
		if orderedChildren[i].GetPageTabOrder() != orderedChildren[j].GetPageTabOrder() {
			return orderedChildren[i].GetPageTabOrder() < orderedChildren[j].GetPageTabOrder()
		}
		return strings.ToLower(orderedChildren[i].GetPageTabLabel()) < strings.ToLower(orderedChildren[j].GetPageTabLabel())
	})
	return append([]IPanel.IPanelPageTab{tabs[0]}, orderedChildren...)
}

// buildBreadcrumbs resolves a page's breadcrumb trail. Explicit crumbs set via
// Breadcrumbs(...) / BreadcrumbsFn(...) always win; otherwise the per-page
// HasBreadcrumbs / NoBreadcrumbs flag decides, and when it's unset the global
// config.DefaultHasBreadcrumbs applies. Enabled pages get a trail derived from
// the page's owning resource (or parent page-tab) followed by the page title.
func buildBreadcrumbs[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) ([]Breadcrumb, error) {
	if crumbs := v.Breadcrumbs.Get(ctx); len(crumbs) > 0 {
		return crumbs, nil
	}
	show := false
	if cfg := config.Config; cfg != nil {
		show = cfg.DefaultHasBreadcrumbs
	}
	// A per-page flag (HasBreadcrumbs / HasBreadcrumbsFn / NoBreadcrumbs)
	// overrides the global default. The zero Resolvable cannot express an
	// explicit "false", so explicit presence is detected via IsStatic/Resolver.
	if v.HasBreadcrumbsBool.IsStatic || v.HasBreadcrumbsBool.Resolver != nil {
		show = v.HasBreadcrumbsBool.Get(ctx)
	}
	if !show {
		return nil, nil
	}
	return deriveBreadcrumbs(ctx, v), nil
}

// deriveBreadcrumbs builds a default trail for a page with breadcrumbs
// enabled: a home crumb for the panel, the page's owning resource (matched by
// request path and page slug) or its parent page-tab when it has one, and the
// page itself as the trailing crumb.
func deriveBreadcrumbs[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) []Breadcrumb {
	crumbs := make([]Breadcrumb, 0, 3)
	if home, ok := panelHomeBreadcrumb(ctx); ok {
		crumbs = append(crumbs, home)
	}
	if parent, ok := resourceParentBreadcrumb(ctx, v); ok {
		crumbs = append(crumbs, parent)
	} else if parent, ok := tabParentBreadcrumb(ctx, v); ok {
		crumbs = append(crumbs, parent)
	}
	name := v.TitleStr.Get(ctx)
	if name == "" {
		name = v.PanelNavElement.GetNavigationLabel()
	}
	if name != "" && !crumbsHaveLast(crumbs, name) {
		crumbs = append(crumbs, Breadcrumb{Name: name})
	}
	return crumbs
}

// panelHomeBreadcrumb builds the leading crumb linking to the panel root. The
// label prefers the panel's configured ID ("admin" → "Admin") and falls back
// to "Home".
func panelHomeBreadcrumb(ctx context.CustomContext) (Breadcrumb, bool) {
	path := ctx.GetPanelPath()
	if path == "" {
		path = "/"
	}
	name := "Home"
	if pnl, ok := ctx.GetRequest().Context().Value(ctxkeys.Panel).(breadcrumbPanel); ok {
		if id := strings.TrimSpace(pnl.GetID()); id != "" {
			name = strings.ToUpper(id[:1]) + id[1:]
		}
	}
	return Breadcrumb{Name: name, URL: path}, true
}

// breadcrumbPanel is the subset of *core/panel.Panel that breadcrumb
// resolution needs. It stays an interface so this package doesn't import the
// panel package (whose internal tests import this one).
type breadcrumbPanel interface {
	GetID() string
	GetPath() string
	GetResources() []resource.INavigableResource
}

// resourceParentBreadcrumb matches the page against its owning resource by
// request path prefix and page slug, and returns a crumb for the resource
// linked to its navigation destination.
func resourceParentBreadcrumb[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) (Breadcrumb, bool) {
	pnl, ok := ctx.GetRequest().Context().Value(ctxkeys.Panel).(breadcrumbPanel)
	if !ok {
		return Breadcrumb{}, false
	}
	reqPath := strings.Trim(strings.TrimPrefix(ctx.GetRequest().URL.Path, ctx.GetPanelPath()), "/")
	for _, res := range pnl.GetResources() {
		slug := strings.Trim(res.GetSlug(), "/")
		if slug == "" || !isPathPrefix(reqPath, slug) {
			continue
		}
		subs, ok := res.(interface{ GetSubPages() []IPanel.IPanelPage })
		if !ok {
			continue
		}
		for _, sp := range subs.GetSubPages() {
			if sp.GetSlug() != v.GetSlug() {
				continue
			}
			url := ""
			if dest, ok := res.(interface{ GetNavigationDestination() string }); ok {
				url = routes.Join(ctx.GetPanelPath(), dest.GetNavigationDestination())
			}
			return Breadcrumb{Name: res.GetNavigationLabel(), URL: url}, true
		}
	}
	return Breadcrumb{}, false
}

// tabParentBreadcrumb returns a crumb for the page's parent page-tab. The tab
// strip (when present) always anchors on the content-bearing parent first, so
// a page with siblings above it can link back to that parent.
func tabParentBreadcrumb[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) (Breadcrumb, bool) {
	tabs := v.PanelPageTab.GetPageTabs()
	if len(tabs) < 2 || tabs[0].GetSlug() == v.GetSlug() {
		// No tab strip, or the first tab is this page itself (no parent above).
		return Breadcrumb{}, false
	}
	resolved, err := routes.Resolve(tabs[0].GetSlug(), ctx.GetRequest())
	if err != nil {
		return Breadcrumb{}, false
	}
	return Breadcrumb{Name: tabs[0].GetPageTabLabel(), URL: ctx.GetPanelPath() + resolved}, true
}

// isPathPrefix reports whether path starts with a whole segment prefix.
func isPathPrefix(path, prefix string) bool {
	if path == prefix {
		return true
	}
	return strings.HasPrefix(path, prefix+"/")
}

// crumbsHaveLast reports whether the final crumb already carries name, so the
// derived trail doesn't repeat it (e.g. a list page titled like its resource).
func crumbsHaveLast(crumbs []Breadcrumb, name string) bool {
	return len(crumbs) > 0 && crumbs[len(crumbs)-1].Name == name
}
