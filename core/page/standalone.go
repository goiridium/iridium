package page

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// MarkStandalone marks each request as one for a standalone page: a page the
// panel shell doesn't wrap, which renders a document of its own. Panels mark
// their StandalonePages, and the app marks pages outside every panel.
func MarkStandalone(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.StandalonePage, true)))
	})
}

// MarkDialogs marks each request as one for a page whose content opens dialogs,
// as a table's actions do (ctxkeys.PageDialogs).
func MarkDialogs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.PageDialogs, true)))
	})
}

// IsStandalone reports whether ctx is a request's for a standalone page.
func IsStandalone(ctx context.Context) bool {
	standalone, _ := ctx.Value(ctxkeys.StandalonePage).(bool)
	return standalone
}

// navigatesContent reports whether r replaces the page's #content, as the
// panel's Spa middleware reads it: ctx.Reload, Redirect or a sidebar link.
func navigatesContent(r *http.Request) bool {
	return r.Method == http.MethodGet && r.Header.Get("HX-Request") == "true" &&
		strings.HasSuffix(r.Header.Get("HX-Target"), "#content")
}

// requestedURI is the URL the browser asked for, with the panel prefix that
// routing strips.
func requestedURI(r *http.Request) string {
	if r.RequestURI != "" {
		return r.RequestURI
	}
	return r.URL.RequestURI()
}

// fromSamePage reports whether a #content navigation reloads the page the
// browser shows (ctx.Reload, a form's reload after submit) rather than
// arriving from another page.
func fromSamePage(r *http.Request) bool {
	current, err := url.Parse(r.Header.Get("HX-Current-URL"))
	if err != nil || current.Path == "" {
		return true
	}
	requested, err := url.ParseRequestURI(requestedURI(r))
	if err != nil {
		return true
	}
	return strings.TrimSuffix(current.Path, "/") == strings.TrimSuffix(requested.Path, "/")
}
