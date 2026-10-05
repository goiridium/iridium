package root

import "context"

type documentTitleKey struct{}

type documentTitle struct {
	page string
}

// WithDocumentTitle is for a full page render: the page records its title
// here while it renders, and the shell's <title> then names the page.
func WithDocumentTitle(ctx context.Context) context.Context {
	return context.WithValue(ctx, documentTitleKey{}, &documentTitle{})
}

// SetDocumentTitle records a page's title for the shell. It reports false
// when the page isn't rendered inside the shell (an HTMX navigation); the
// page then renders its own <title>, which htmx applies.
func SetDocumentTitle(ctx context.Context, title string) bool {
	holder, ok := ctx.Value(documentTitleKey{}).(*documentTitle)
	if !ok || holder == nil {
		return false
	}
	holder.page = title
	return true
}

// PageTitle is the title the page recorded for the shell, or "".
func PageTitle(ctx context.Context) string {
	if holder, ok := ctx.Value(documentTitleKey{}).(*documentTitle); ok && holder != nil {
		return holder.page
	}
	return ""
}

// DocumentTitle is the text of the <title>: the page title and the app name.
func DocumentTitle(page, app string) string {
	switch {
	case page == "":
		return app
	case app == "":
		return page
	default:
		return page + " | " + app
	}
}
