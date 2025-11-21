package typed

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/layout/page"
	pages2 "github.com/iridiumgo/iridium/view/pages"
)

func PageViews[T any]() {
	bootstrap.RegisterNamedView[*page.CrudContentPage](
		views.PagePanelForm, func(u *page.CrudContentPage) (templ.Component, error) {
			return u.Component(), nil
		},
	)

	// Error pages (static views)
	bootstrap.RegisterNamedView[*pages2.ErrorPageData](
		views.ErrorView, func(u *pages2.ErrorPageData) (templ.Component, error) {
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
