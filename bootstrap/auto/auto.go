package auto

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/view/pages"
)

func init() {

	// Error Pages
	bootstrap.RegisterNamedView[pages.ErrorPageData](bootstrap.ErrorView, func(u pages.ErrorPageData) (templ.Component, error) {
		return pages.ErrorPage(u), nil
	})
	bootstrap.RegisterStaticView(bootstrap.ErrorNotFoundView, pages.NotFoundPage())
	bootstrap.RegisterStaticView(bootstrap.ErrorInternalServerErrorView, pages.InternalServerErrorPage())
	bootstrap.RegisterStaticView(bootstrap.ErrorForbiddenPageView, pages.ForbiddenPage())
	bootstrap.RegisterStaticView(bootstrap.ErrorUnauthorizedView, pages.UnauthorizedPage())
	bootstrap.RegisterStaticView(bootstrap.ErrorBadRequestView, pages.BadRequestPage())
	bootstrap.RegisterStaticView(bootstrap.ErrorServiceUnavailableView, pages.ServiceUnavailablePage())
}
