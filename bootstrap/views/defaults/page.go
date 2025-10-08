package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	page2 "github.com/iridiumgo/iridium/core/page"
	form2 "github.com/iridiumgo/iridium/core/page/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	table2 "github.com/iridiumgo/iridium/core/page/table"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/view/layout/page"
	pages2 "github.com/iridiumgo/iridium/view/pages"
)

func pageViews() {

	bootstrap.RegisterNamedView[page.CrudContentPage](
		views.PagePanelForm, func(u page.CrudContentPage) (templ.Component, error) {
			return u.Component(), nil
		},
	)

	bootstrap.RegisterNamedView[table2.TablePageInstance[models.User]](
		views.PagePanelTable, func(u table2.TablePageInstance[models.User]) (templ.Component, error) {
			contentPage := page.CrudContentPage{
				CRUDPageWrapper: page.CRUDPageWrapper{
					PanelPageConcrete: panel.PanelPageConcrete{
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
					PanelPageConcrete: panel.PanelPageConcrete{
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
