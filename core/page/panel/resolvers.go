package panel

import (
	"errors"
	"fmt"
	"net/http"
	"sort"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/widget"
)

// Each page kind registers its own resolvers when a page of it is built, so
// a model with only form pages doesn't compile or link the table page, and
// the table it renders, for its type.

// RegisterPageResolvers registers the resolvers of every page kind for T.
// Each page constructor registers its own kind's when a page is built, so an
// app doesn't need to call it.
func RegisterPageResolvers[T core.Model]() {
	registerPanelPageResolvers[*ctxPanel.PanelPage]()
	registerPanelPageResolvers[*ctxPanel.PanelPageRecord[T]]()
	registerFormRecordPageResolvers[T]()
	registerFormPageResolvers[T]()
	registerCustomPageResolvers()
	registerTablePageResolvers[T]()
}

// registerPanelPageResolvers registers the resolver of the chrome every panel
// page shares (title, header actions, widgets, tabs) for its context type.
func registerPanelPageResolvers[PageContext context.CustomContext]() {
	// Navigation metadata (PanelNavElement / PanelPageTab) resolves through
	// registered resolvers; register them once alongside the page resolvers.
	IPanel.RegisterNavResolvers()
	registerPageResolverOnce[*PanelPageResolvable[PageContext]](func() {
		bootstrap.RegisterContextResolver[*PanelPageResolvable[PageContext], *PanelPageConcrete, PageContext](
			resolvers.BasePanelPageResolver, func(ctx PageContext, v *PanelPageResolvable[PageContext]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[PageContext](ctx, v)
			},
		)
	})
}

func registerFormRecordPageResolvers[T core.Model]() {
	registerPageResolverOnce[*PanelFormRecordPage[T]](func() {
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
		bootstrap.RegisterContextFactory[*CustomPanelPage, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *CustomPanelPage) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*CustomPanelPage, *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(ctx *ctxPanel.PanelPage, v *CustomPanelPage) (*PanelPageInstance, error) {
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
		bootstrap.RegisterContextFactory[*PanelTablePage[T], *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelTablePage[T]) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelTablePage[T], *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelTablePage[T]) (*PanelPageInstance, error) {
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
func resolvePanelPage[Context context.CustomContext](ctx Context, v *PanelPageResolvable[Context]) (*PanelPageConcrete, error) {
	return bootstrap.ResolveConcreteWithContext[*PanelPageResolvable[Context], *PanelPageConcrete, Context](
		ctx, resolvers.BasePanelPageResolver, v,
	)
}

// resolvePageWidgets resolves a page's widgets for this request. A hidden
// widget is left out before its content (a table's rows, a form's record) is
// loaded, and one whose content could not be resolved keeps its slot with the
// inline rendering error.
func resolvePageWidgets[Context context.CustomContext](ctx Context, widgets []widget.IWidgetResolvable) []widget.IWidgetConcrete {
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

func resolveBasePanelPage[Context context.CustomContext](ctx Context, v *PanelPageResolvable[Context]) (*PanelPageConcrete, error) {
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

	return &PanelPageConcrete{
		TitleStr:            v.TitleStr.Get(ctx),
		DescriptionStr:      v.DescriptionStr.Get(ctx),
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
	navCtx := ctxPanel.NewPanelPageContext(ctx.GetRequest(), ctx.GetWriter())

	resolved := make([]*IPanel.PageTabConcrete, 0, len(tabs))
	for _, tab := range tabs {
		concrete := IPanel.ResolvePageTabConcrete(tab, navCtx)
		if nav, ok := tab.(IPanel.IResolvableNavElement); ok && concrete.Visible {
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
		// (e.g. shown only in the sidebar). See PageTabHidden.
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
func sortPageTabs(tabs []*IPanel.PageTabConcrete) []*IPanel.PageTabConcrete {
	if len(tabs) < 2 {
		return tabs
	}
	orderedChildren := append([]*IPanel.PageTabConcrete(nil), tabs[1:]...)
	sort.SliceStable(orderedChildren, func(i, j int) bool {
		return orderedChildren[i].Order < orderedChildren[j].Order
	})
	return append([]*IPanel.PageTabConcrete{tabs[0]}, orderedChildren...)
}
