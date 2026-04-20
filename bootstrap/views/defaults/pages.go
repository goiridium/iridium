package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	new2 "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/view/root/page"
)

func pageViews() {
	bootstrap.RegisterNamedView[*new2.BasePageInstance](
		views.BasePage, func(u *new2.BasePageInstance) (templ.Component, error) {
			if u.ContentObj == nil {
				return templ.NopComponent, nil
			}
			return page.NewBasePage(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*panel.PanelPageInstance](
		views.PanelPage, func(u *panel.PanelPageInstance) (templ.Component, error) {
			return page.NewPanelPage(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[*page.CrudContentPage](
		views.PagePanelForm, func(u *page.CrudContentPage) (templ.Component, error) {
			return u.Component(), nil
		},
	)

	// Error pages (static views)
	bootstrap.RegisterNamedView[*page.ErrorPageData](
		views.ErrorView, func(u *page.ErrorPageData) (templ.Component, error) {
			return page.ErrorPage(u), nil
		},
	)
	bootstrap.RegisterStaticView(views.ErrorNotFoundView, page.NotFoundPage())
	bootstrap.RegisterStaticView(views.ErrorInternalServerErrorView, page.InternalServerErrorPage())
	bootstrap.RegisterStaticView(views.ErrorForbiddenPageView, page.ForbiddenPage())
	bootstrap.RegisterStaticView(views.ErrorUnauthorizedView, page.UnauthorizedPage())
	bootstrap.RegisterStaticView(views.ErrorBadRequestView, page.BadRequestPage())
	bootstrap.RegisterStaticView(views.ErrorServiceUnavailableView, page.ServiceUnavailablePage())
}
