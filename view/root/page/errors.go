package page

import (
	"context"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

// ErrorHomeURL returns where an error page's link leads, as the ErrorPages
// middleware set it on the request, or "" when the page has no link. An app
// that overrides a status's error view reads it from here.
func ErrorHomeURL(ctx context.Context) string {
	url, _ := ctx.Value(ctxkeys.ErrorHomeURL).(string)
	return url
}

func errorPageData(ctx context.Context, status, titleKey, descKey string) *ErrorPageData {
	data := &ErrorPageData{
		StatusCode:     status,
		TitleStr:       i18n.T(ctx, titleKey),
		DescriptionStr: i18n.T(ctx, descKey),
		HomeURL:        ErrorHomeURL(ctx),
	}
	if data.HomeURL != "" {
		data.HomeLabelStr = i18n.T(ctx, "errors.page.home_link")
	}
	return data
}
