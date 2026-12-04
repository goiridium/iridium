package pages

import (
	"errors"
	"fmt"
	"net/http"
	"sort"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

// Each page kind registers its own resolvers when a page of it is built, so
// a model with only form pages doesn't compile or link the table page, and
// the table it renders, for its type.

// RegisterPageResolvers registers the resolvers of every page kind for T.
// Each page constructor registers its own kind's when a page is built, so an
// app doesn't need to call it.
func RegisterPageResolvers[T core.Model]() {
	registerPanelPageResolvers[*ctxpanel.PanelPage]()
	registerPanelPageResolvers[*ctxpanel.PanelPageRecord[T]]()
	registerFormRecordPageResolvers[T]()
	registerFormPageResolvers[T]()
	registerCustomPageResolvers()
	registerTablePageResolvers[T]()
}

// registerPanelPageResolvers registers the resolver of the chrome every panel
// page shares (title, header actions, widgets, tabs) for its context type.
func registerPanelPageResolvers[PageContext ctxbase.CustomContext]() {
	// Navigation metadata (PanelNavElement / PanelPageTab) resolves through
	// registered resolvers; register them once alongside the page resolvers.
	RegisterNavResolvers()
	registerPageResolverOnce[*PanelPageResolvable[PageContext]](func() {
		registry.RegisterContextResolver[*PanelPageResolvable[PageContext], *PanelPageConcrete, PageContext](
			resolvers.BasePanelPageResolver, func(ctx PageContext, v *PanelPageResolvable[PageContext]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[PageContext](ctx, v)
			},
		)
	})
}

func registerFormRecordPageResolvers[T core.Model]() {
	registerPageResolverOnce[*PanelFormRecordPage[T]](func() {
		registry.RegisterContextFactory[*PanelFormRecordPage[T], *ctxpanel.PanelPageRecord[T]](
			resolvers.RecordFormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormRecordPage[T]) (*ctxpanel.PanelPageRecord[T], error) {
				dCtx := ctxdriver.NewResolveContext(w, r)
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
				return &ctxpanel.PanelPageRecord[T]{
					PanelPage: &ctxpanel.PanelPage{
						Context: ctxbase.NewContext(r, w),
					},
					Model:          model,
					RecordParamStr: v.RecordParamStr,
				}, nil
			},
		)

		registry.RegisterContextResolver[*PanelFormRecordPage[T], *PanelPageInstance, *ctxpanel.PanelPageRecord[T]](
			resolvers.RecordFormPanelPageResolver, func(ctx *ctxpanel.PanelPageRecord[T], v *PanelFormRecordPage[T]) (*PanelPageInstance, error) {
				formPageContent, err := v.FormPage.Form.ResolveComponentRaw(ctx.GetWriter(), ctx.GetRequest())
				if err != nil {
					return nil, fmt.Errorf("resolve record panel form component: %w", err)
				}

				panelPageConcrete, err := resolvePanelPage(ctx, v.PanelPageResolvable)
				if err != nil {
					return nil, err
				}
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
	})
}

func registerFormPageResolvers[T core.Model]() {
	registerPageResolverOnce[*PanelFormPage[T]](func() {
		registry.RegisterContextFactory[*PanelFormPage[T], *ctxpanel.PanelPage](
			resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormPage[T]) (*ctxpanel.PanelPage, error) {
				return &ctxpanel.PanelPage{
					Context: ctxbase.NewContext(r, w),
				}, nil
			},
		)

		registry.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *ctxpanel.PanelPage](
			resolvers.FormPanelPageResolver, func(ctx *ctxpanel.PanelPage, v *PanelFormPage[T]) (*PanelPageInstance, error) {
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
				panelPageConcrete, err := resolvePanelPage(ctx, v.PanelPageResolvable)
				if err != nil {
					return nil, err
				}
				return &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: &page.BasePageInstance{
						Name:       v.NameStr,
						Slug:       v.SlugStr,
						ContentObj: comp,
					},
				}, nil
			},
		)
	})
}

func registerCustomPageResolvers() {
	registerPageResolverOnce[*CustomPanelPage](func() {
		registry.RegisterContextFactory[*CustomPanelPage, *ctxpanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *CustomPanelPage) (*ctxpanel.PanelPage, error) {
				return &ctxpanel.PanelPage{
					Context: ctxbase.NewContext(r, w),
				}, nil
			},
		)

		registry.RegisterContextResolver[*CustomPanelPage, *PanelPageInstance, *ctxpanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(ctx *ctxpanel.PanelPage, v *CustomPanelPage) (*PanelPageInstance, error) {
				panelPageConcrete, err := resolvePanelPage(ctx, v.PanelPageResolvable)
				if err != nil {
					return nil, err
				}
				return &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: &page.BasePageInstance{
						Name:       v.NameStr,
						Slug:       v.SlugStr,
						ContentObj: v.ContentObj,
					},
				}, nil
			},
		)
	})
}

func registerTablePageResolvers[T core.Model]() {
	registerPageResolverOnce[*PanelTablePage[T]](func() {
		registry.RegisterContextFactory[*PanelTablePage[T], *ctxpanel.PanelPage](
			resolvers.TablePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelTablePage[T]) (*ctxpanel.PanelPage, error) {
				return &ctxpanel.PanelPage{
					Context: ctxbase.NewContext(r, w),
				}, nil
			},
		)

		registry.RegisterContextResolver[*PanelTablePage[T], *PanelPageInstance, *ctxpanel.PanelPage](
			resolvers.TablePanelPageResolver, func(ctx *ctxpanel.PanelPage, v *PanelTablePage[T]) (*PanelPageInstance, error) {
				formPageContent, err := v.TablePage.content(ctx.GetWriter(), ctx.GetRequest())
				if err != nil {
					return nil, err
				}
				panelPageConcrete, err := resolvePanelPage(ctx, v.PanelPageResolvable)
				if err != nil {
					return nil, err
				}
				return &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: &page.BasePageInstance{
						Name:       v.TablePage.NameStr,
						Slug:       v.TablePage.BasePage.SlugStr,
						ContentObj: formPageContent,
					},
				}, nil
			},
		)
	})
}

// resolvePanelPage resolves a page's chrome (title, header actions, widgets,
// tabs) through the registered resolver, returning its error so the page
// fails with an error response instead of rendering a nil page.
func resolvePanelPage[Context ctxbase.CustomContext](ctx Context, v *PanelPageResolvable[Context]) (*PanelPageConcrete, error) {
	return registry.ResolveConcreteWithContext[*PanelPageResolvable[Context], *PanelPageConcrete, Context](
		ctx, resolvers.BasePanelPageResolver, v,
	)
}

// resolvePageWidgets resolves a page's widgets for this request. A hidden
// widget is left out before its content (a table's rows, a form's record) is
// loaded, and one whose content could not be resolved keeps its slot with the
// inline rendering error.
func resolvePageWidgets[Context ctxbase.CustomContext](ctx Context, widgets []widget.IWidgetResolvable) []widget.IWidgetConcrete {
	resolved := make([]widget.IWidgetConcrete, 0, len(widgets))
	for _, wid := range widgets {
		if hideable, ok := wid.(interface {
			HiddenFor(http.ResponseWriter, *http.Request) bool
		}); ok && hideable.HiddenFor(ctx.GetWriter(), ctx.GetRequest()) {
			continue
		}
		concrete := widget.OrUnavailable(wid.ResolveViaRequest(ctx.GetRequest(), ctx.GetWriter()), wid.GetSlug())
		if hidden, ok := concrete.(interface{ IsHidden() bool }); ok && hidden.IsHidden() {
			continue
		}
		resolved = append(resolved, concrete)
	}
	return resolved
}

// contentSize is a page's own content size, or else the app's
// DefaultScreenSize as configured when the page resolves: a page is often
// built (in a package-level variable, say) before the app sets its
// configuration.
func contentSize[C ctxbase.CustomContext](own tools.Resolvable[C, enum.PageSize], ctx C) enum.PageSize {
	if own.IsSet() {
		return own.Get(ctx)
	}
	return config.Config.GetDefaultScreenSize()
}

func resolveBasePanelPage[Context ctxbase.CustomContext](ctx Context, v *PanelPageResolvable[Context]) (*PanelPageConcrete, error) {
	var headerActions = make([]actions.IActionConcrete, 0, len(v.HeaderActionsArr))
	for _, a := range v.HeaderActionsArr {
		if resolved := a.Resolve(ctx); resolved != nil {
			headerActions = append(headerActions, resolved)
		}
	}

	headerWidgets := resolvePageWidgets(ctx, v.HeaderWidgetsArr)
	footerWidgets := resolvePageWidgets(ctx, v.FooterWidgetsArr)

	headerColumns := v.HeaderColumnsMap.Get(ctx)
	footerColumns := v.FooterColumnsMap.Get(ctx)

	// When a widget grid is configured, constrain each widget's span against the
	// grid's column count (mirrors how form fields are constrained to the form
	// grid). This resolves SpanFull (empty) to the full width, defaults unset
	// spans to a single column, and clamps oversized spans.
	if len(headerColumns) > 0 {
		for _, wc := range headerWidgets {
			fieldutil.ConstrainColumnSpans(headerColumns, wc)
		}
	}
	if len(footerColumns) > 0 {
		for _, wc := range footerWidgets {
			fieldutil.ConstrainColumnSpans(footerColumns, wc)
		}
	}

	pageTabs, err := buildPageTabs(ctx, v.PanelPageTab.GetPageTabs())
	if err != nil {
		return nil, err
	}

	return &PanelPageConcrete{
		TitleStr:            v.TitleStr.Get(ctx),
		DescriptionStr:      v.DescriptionStr.Get(ctx),
		HeaderActionsArr:    headerActions,
		HeaderWidgetsArr:    headerWidgets,
		FooterWidgetsArr:    footerWidgets,
		HeaderColumnsMap:    headerColumns,
		FooterColumnsMap:    footerColumns,
		ContentSizeEnum:     contentSize(v.ContentSizeEnum, ctx),
		VerticalPaddingStr:  v.VerticalPaddingStr.Get(ctx),
		AttributesObj:       v.AttributesObj,
		HeaderAttributesObj: v.HeaderAttributesObj,
		HeaderComponentsArr: v.HeaderComponentsArr,
		PageTabsArr:         pageTabs,
	}, nil
}

func buildPageTabs(ctx ctxbase.CustomContext, tabs []IPanelPageTab) ([]PageTabConcrete, error) {
	if len(tabs) == 0 {
		return nil, nil
	}
	prefix := ctx.PanelPath()
	currentPath := ""
	if r := ctx.GetRequest(); r != nil && r.URL != nil {
		currentPath = prefix + r.URL.Path
	}
	navCtx := ctxpanel.NewPanelPageContext(ctx.GetRequest(), ctx.GetWriter())

	resolved := make([]*PageTabConcrete, 0, len(tabs))
	for _, tab := range tabs {
		concrete := ResolvePageTabConcrete(tab, navCtx)
		if nav, ok := tab.(IResolvableNavElement); ok && concrete.Visible {
			// A tab follows its page's CanAccess as the sidebar does: left
			// out, or greyed out when denied entries are shown.
			if access := nav.ResolveNavElement(navCtx); access.Locked {
				concrete.Locked = true
				concrete.Visible = access.ShowDenied
			}
		}
		if concrete.Visible && !concrete.Locked {
			// URL and active state derive from the tab's slug, which lives on the
			// nav element (available through the interface) rather than the tab
			// metadata resolver. Hidden tabs stay in the resolved slice so the
			// parent-first ordering remains stable, but do not require route
			// parameters that are unavailable on the current request.
			url, err := routes.Resolve(tab.GetSlug(), ctx.GetRequest())
			if err != nil {
				// A visible tab must be linkable from every page sharing the
				// strip. This is a configuration error, not a missing record,
				// so it is reported as a server error rather than a 404.
				return nil, fmt.Errorf("page tab %q cannot be linked from this page: %v", tab.GetSlug(), err)
			}
			concrete.URL = prefix + url
			concrete.IsActive = currentPath == concrete.URL
		}
		resolved = append(resolved, concrete)
	}

	ordered := sortPageTabs(resolved)

	out := make([]PageTabConcrete, 0, len(ordered))
	for _, tab := range ordered {
		// Allow a page to opt out of the tab strip while still being reachable
		// (e.g. shown only in the sidebar). See TabHidden.
		if !tab.Visible {
			continue
		}
		out = append(out, *tab)
	}
	return out, nil
}

// sortPageTabs orders resolved tabs. shareTabsWithSubPages always places the
// content-bearing parent first; that anchor stays stable while the related
// sub-pages sort by their per-request order beneath it, tabs of the same order
// in the order they were registered.
func sortPageTabs(tabs []*PageTabConcrete) []*PageTabConcrete {
	if len(tabs) < 2 {
		return tabs
	}
	orderedChildren := append([]*PageTabConcrete(nil), tabs[1:]...)
	sort.SliceStable(orderedChildren, func(i, j int) bool {
		return orderedChildren[i].Order < orderedChildren[j].Order
	})
	return append([]*PageTabConcrete{tabs[0]}, orderedChildren...)
}
