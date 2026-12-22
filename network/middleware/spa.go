package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/view/root"
	"github.com/goiridium/iridium/view/root/app"
)

// ResponseWriter wrapper to capture response
type responseWriter struct {
	http.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.body.Write(b)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.status = statusCode
}

// discardUnsent drops the captured page; none of it is sent before the
// handler returns.
func (rw *responseWriter) discardUnsent() bool {
	rw.body.Reset()
	rw.status = http.StatusOK
	return true
}

// Spa is the panel's full-page/partial response dispatcher. On HTMX, JSON, or
// explicit Wrap=false requests it streams the inner handler's response
// unchanged (partial). On regular navigations and refreshes it buffers the
// inner response and wraps it in the panel's AppRoot shell so the client
// always receives a complete HTML document.
//
// The shell (its lang attribute and the navigation) renders with the request
// Spa receives, so middleware listed after Spa in PanelMiddleware changes the
// page content but not the shell. List Lang first:
// PanelMiddleware(middleware.Lang, middleware.Spa, ...).
//
// Caching: because the same URL legitimately serves two different bodies
// depending on the HX-Request header, we advertise that via Vary. Vary alone
// is unreliable across browsers for heuristic caching (Safari in particular
// has known bugs with custom Vary headers), so panel HTML responses are also
// marked no-store to guarantee the browser refetches on refresh instead of
// replaying a cached HTMX fragment.
func Spa(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "HX-Request")
			accept := r.Header.Get("Accept")

			// Uploads stream to and from the uploader untouched. Static assets
			// are served outside the panel, so a dot in the path (a record key
			// such as an email address or a version) is still a panel page.
			if strings.HasSuffix(r.URL.Path, routes.FormFileUploadRoute) {
				next.ServeHTTP(w, r)
				return
			}
			// Event streams must retain the underlying writer's flushing support.
			if strings.Contains(accept, "text/event-stream") {
				next.ServeHTTP(w, r)
				return
			}

			// Panel HTML is request-specific (partial vs wrapped). Prevent
			// browsers from replaying a cached HTMX fragment on refresh.
			w.Header().Set("Cache-Control", "no-store")

			// A standalone page renders a document of its own, without the
			// panel's chrome.
			if standalone, _ := r.Context().Value(ctxkeys.StandalonePage).(bool); standalone {
				next.ServeHTTP(w, r)
				return
			}

			panelValue := r.Context().Value(ctxkeys.Panel)
			if panelValue == nil {
				next.ServeHTTP(w, r)
				return
			}
			p, ok := panelValue.(*panel.Panel)
			if !ok {
				report.Error(r, fmt.Errorf("Spa: the request's panel is a %T, not a *panel.Panel", panelValue))
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
				return
			}

			if r.Header.Get("Wrap") == "false" {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("HX-Request") == "true" {
				if navigatesContent(r) {
					next.ServeHTTP(&navRouteWriter{ResponseWriter: w, token: func() string { return p.NavRouteToken(r) }}, r)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			if accept == "application/json" || strings.Contains(accept, "application/json") {
				next.ServeHTTP(w, r)
				return
			}

			// For full page requests (browser refresh, direct URL entry), wrap the content
			WrapContent(next, w, r, p)
		},
	)
}

// navigatesContent reports whether r replaces the panel's content: a sidebar
// link, an HX-Location or a history restore.
func navigatesContent(r *http.Request) bool {
	return r.Method == http.MethodGet && strings.HasSuffix(r.Header.Get("HX-Target"), "#content")
}

// navRouteWriter gives a content navigation's response the signed copy of
// the page's route values the sidebar is filled from, once the page has
// answered with its content: not on a refusal, an error or a redirect.
type navRouteWriter struct {
	http.ResponseWriter
	token       func() string
	wroteHeader bool
}

func (w *navRouteWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		header := w.Header()
		answered := status == http.StatusOK &&
			strings.Contains(header.Get("Content-Type"), "text/html") &&
			header.Get("HX-Redirect") == "" && header.Get("HX-Location") == "" && header.Get("HX-Refresh") == ""
		if answered {
			if token := w.token(); token != "" {
				header.Set(routes.NavRouteHeader, token)
			}
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *navRouteWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *navRouteWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// discardUnsent drops a page that failed after it started, and the route
// values it was given, while the writer beneath still holds it.
func (w *navRouteWriter) discardUnsent() bool {
	if w.wroteHeader && !discardUnsent(w.ResponseWriter) {
		return false
	}
	w.wroteHeader = false
	w.Header().Del(routes.NavRouteHeader)
	return true
}

// WrapContent will only wrap the content that is marked text/html that was not requested by HTMX
// Everything else is passed through with modification
func WrapContent(next http.Handler, w http.ResponseWriter, r *http.Request, p *panel.Panel) {
	captured := &responseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		status:         http.StatusOK,
	}
	// The page records its title while it renders, for the shell's <title>.
	r = r.WithContext(root.WithDocumentTitle(r.Context()))

	// Execute the handler into our buffer
	next.ServeHTTP(captured, r)

	// Check the Content-Type set by the handler.
	contentType := w.Header().Get("Content-Type")

	if !strings.Contains(contentType, "text/html") {
		w.WriteHeader(captured.status)
		_, _ = w.Write(captured.body.Bytes())
		return
	}

	// IF it IS HTML, wrap it in the SPA shell
	if captured.status == http.StatusOK {
		contentComponent := templ.ComponentFunc(
			func(ctx context.Context, w io.Writer) error {
				_, err := w.Write(captured.body.Bytes())
				return err
			},
		)

		rootWithContent := app.AppRoot(p.Resolve(w, r), contentComponent)

		if err := rootWithContent.Render(r.Context(), w); err != nil {
			report.Errorf(r, "Spa: rendering the panel around the page failed: %w", err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
	} else {
		// If the status was not OK (e.g., 404, 500), pass through the error page/text.
		// The header is already committed by WriteHeader so a Write failure here
		// means the connection is broken; log and move on - we can't send a new
		// status to the client at this point.
		w.WriteHeader(captured.status)
		if _, err := w.Write(captured.body.Bytes()); err != nil {
			logger.Error("spa: failed to write captured error body: " + err.Error())
		}
	}
}
