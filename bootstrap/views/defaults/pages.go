package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	new2 "github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/view/root/page"
)

func pageViews() {
	registry.RegisterNamedView[*new2.BasePageInstance](
		views.BasePage, func(u *new2.BasePageInstance) (templ.Component, error) {
			if u.ContentObj == nil {
				return templ.NopComponent, nil
			}
			return page.NewBasePage(u).Component(), nil
		},
	)

	registry.RegisterNamedView[*pages.PanelPageInstance](
		views.PanelPage, func(u *pages.PanelPageInstance) (templ.Component, error) {
			return page.NewPanelPage(u).Component(), nil
		},
	)

	// Error pages (static views)
	registry.RegisterNamedView[*page.ErrorPageData](
		views.ErrorView, func(u *page.ErrorPageData) (templ.Component, error) {
			return page.ErrorPage(u), nil
		},
	)
	registry.RegisterStaticView(views.ErrorNotFoundView, page.NotFoundPage())
	registry.RegisterStaticView(views.ErrorInternalServerErrorView, page.InternalServerErrorPage())
	registry.RegisterStaticView(views.ErrorForbiddenPageView, page.ForbiddenPage())
	registry.RegisterStaticView(views.ErrorUnauthorizedView, page.UnauthorizedPage())
	registry.RegisterStaticView(views.ErrorBadRequestView, page.BadRequestPage())
	registry.RegisterStaticView(views.ErrorServiceUnavailableView, page.ServiceUnavailablePage())
}
