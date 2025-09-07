package defaults

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	page2 "github.com/asosick/iridium/core/page"
	form2 "github.com/asosick/iridium/core/page/form"
	table2 "github.com/asosick/iridium/core/page/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/view/layout/page"
	pages2 "github.com/asosick/iridium/view/pages"
)

func pages() {
	// Build PanelPageContext from (w,r,v) when resolving a PanelPageResolvable
	bootstrap.RegisterContextFactory[page2.PanelPageResolvable, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ page2.PanelPageResolvable) (*iridiumContext.PanelPageContext, error) {
			return iridiumContext.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve PanelPageResolvable -> PanelPageConcrete using a typed, context-aware resolver
	bootstrap.RegisterContextResolver[page2.PanelPageResolvable, page2.PanelPageConcrete, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(ctx *iridiumContext.PanelPageContext, v page2.PanelPageResolvable) (page2.PanelPageConcrete, error) {
			// Resolve header actions and widgets
			var actions = make([]action.IActionConcrete, 0, len(v.HeaderActionsArr))
			for _, a := range v.HeaderActionsArr {
				actions = append(actions, a.Resolve(ctx.Writer, ctx.Request))
			}
			var widgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
			// TOdo - update widget context to new methods
			wctx := iridiumContext.NewWidgetContext(ctx.Request, ctx.Writer)
			for _, wid := range v.HeaderWidgetsArr {
				widgets = append(widgets, wid.Resolve(wctx))
			}

			return page2.PanelPageConcrete{
				BasePage:           page2.BasePage{},
				DescriptionStr:     "",
				HasBreadCrumbsBool: false,
				HeaderActionsArr:   actions,
				IconObj:            icons.Sheet,
				HeaderWidgetsArr:   widgets,
			}, nil
		},
	)

	// Views for page wrappers
	bootstrap.RegisterNamedView[page.CrudContentPage](
		views.PagePanelForm, func(u page.CrudContentPage) (templ.Component, error) {
			return u.Component(), nil
		},
	)

	bootstrap.RegisterNamedView[table2.TablePageInstance](
		views.PagePanelTable, func(u table2.TablePageInstance) (templ.Component, error) {
			contentPage := page.CrudContentPage{
				CRUDPageWrapper: page.CRUDPageWrapper{
					PanelPageConcrete: page2.PanelPageConcrete{
						BasePage: page2.BasePage{
							Name: u.Name,
						},
						TitleStr:           u.TitleStr,
						HasBreadCrumbsBool: u.HasBreadCrumbsBool,
						IconObj:            u.IconObj,
						DescriptionStr:     u.DescriptionStr,
						HeaderActionsArr:   u.HeaderActionsArr,
						HeaderWidgetsArr:   u.HeaderWidgetsArr,
					},
				},
				Content: util.UnwrapComponent(
					bootstrap.ResolveTypedView(views.TableViewBase, u.Table),
				),
			}
			return contentPage.Component(), nil
		},
	)

	bootstrap.RegisterNamedView[form2.FormPageInstance](
		views.PagePanelForm, func(u form2.FormPageInstance) (templ.Component, error) {
			contentPage := page.CrudContentPage{
				CRUDPageWrapper: page.CRUDPageWrapper{
					PanelPageConcrete: page2.PanelPageConcrete{
						BasePage: page2.BasePage{
							Name: u.Name,
						},
						TitleStr:           u.TitleStr,
						HasBreadCrumbsBool: u.HasBreadCrumbsBool,
						IconObj:            u.IconObj,
						DescriptionStr:     u.DescriptionStr,
						HeaderActionsArr:   u.HeaderActionsArr,
						HeaderWidgetsArr:   u.HeaderWidgetsArr,
					},
				},
				Content: util.UnwrapComponent(
					bootstrap.ResolveTypedView(views.FormViewBase, u.Form),
				),
			}
			return contentPage.Component(), nil
		},
	)

	// Error pages (static views)
	bootstrap.RegisterNamedView[pages2.ErrorPageData](
		views.ErrorView, func(u pages2.ErrorPageData) (templ.Component, error) {
			return pages2.ErrorPage(u), nil
		},
	)
	bootstrap.RegisterStaticView(views.ErrorNotFoundView, pages2.NotFoundPage())
	bootstrap.RegisterStaticView(views.ErrorInternalServerErrorView, pages2.InternalServerErrorPage())
	bootstrap.RegisterStaticView(views.ErrorForbiddenPageView, pages2.ForbiddenPage())
	bootstrap.RegisterStaticView(views.ErrorUnauthorizedView, pages2.UnauthorizedPage())
	bootstrap.RegisterStaticView(views.ErrorBadRequestView, pages2.BadRequestPage())
	bootstrap.RegisterStaticView(views.ErrorServiceUnavailableView, pages2.ServiceUnavailablePage())
}
