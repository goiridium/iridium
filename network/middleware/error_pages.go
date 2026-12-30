package middleware

import (
	"bytes"
	stdcontext "context"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"

	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/view/root"
)

// maxErrorMessageBytes bounds how much of an error response's own body is
// kept to be passed on as an HTMX request's error message.
const maxErrorMessageBytes = 4 << 10

// ErrorPages middleware intercepts error responses and replaces them with
// custom pages. Other responses (streams such as SSE and downloads included)
// pass straight through as they are written. Inside a panel, each page links
// back to the panel's root; ErrorPagesWithHome picks another destination.
//
// A panic beneath it is a 500 like any other: it is reported as Recovery
// reports one, and the page says nothing of it. When part of the response has
// already gone out, or a request asks for no pages, the panic goes on to
// Recovery, which stays first in Middleware for those and for the routes
// ErrorPages doesn't wrap.
func ErrorPages(next http.Handler) http.Handler {
	return errorPages(next, "")
}

// ErrorPagesWithHome is ErrorPages with the error pages' link leading to
// route (a path such as "/admin/orders", or a full URL) instead of the
// panel's root. Outside a panel, it gives the pages a link they otherwise
// lack. An empty route keeps the default.
//
//	PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPagesWithHome("/admin/orders"))
func ErrorPagesWithHome(route string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return errorPages(next, route)
	}
}

// errorHomeURL is where an error page links: the app's route, else the root
// of the panel serving the request, else nowhere.
func errorHomeURL(r *http.Request, route string) string {
	if route != "" {
		return route
	}
	panelPath, _ := r.Context().Value(ctxkeys.PanelPath).(string)
	return panelPath
}

func errorPages(next http.Handler, home string) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Wrap") == "false" {
				next.ServeHTTP(w, r)
				return
			}

			captured := &responseCapture{
				ResponseWriter: w,
				status:         http.StatusOK,
				header:         make(http.Header), // separate header map
			}
			captured.serve(next, r)

			if !captured.intercepted {
				// A handler that wrote nothing still answers 200 with its headers.
				captured.commit()
				return
			}

			// The error's own headers (Allow, Retry-After, WWW-Authenticate,
			// cookies, HX-Trigger) stay; those that describe its body go, since
			// the page replaces the body.
			copyErrorHeaders(w.Header(), captured.header)

			if r.Header.Get("HX-Request") == "true" {
				writeHTMXError(w, r, captured)
				return
			}

			view := viewname.ErrorInternalServerErrorView
			switch captured.status {
			case http.StatusNotFound:
				view = viewname.ErrorNotFoundView
			case http.StatusForbidden:
				view = viewname.ErrorForbiddenPageView
			case http.StatusUnauthorized:
				view = viewname.ErrorUnauthorizedView
			case http.StatusBadRequest:
				view = viewname.ErrorBadRequestView
			case http.StatusServiceUnavailable:
				view = viewname.ErrorServiceUnavailableView
			}
			comp, err := registry.ResolveStaticView(view)
			if err != nil {
				report.Errorf(r, "ErrorPages: the error page can't be resolved: %w", err)
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
				return
			}
			if url := errorHomeURL(r, home); url != "" {
				r = r.WithContext(stdcontext.WithValue(r.Context(), ctxkeys.ErrorHomeURL, url))
			}
			renderErrorPage(w, r, captured.status, comp)
		},
	)
}

// errorMessageKeys returns the translation keys of the title and description
// shown for an error status.
func errorMessageKeys(statusCode int) (titleKey, descKey string) {
	switch statusCode {
	case http.StatusNotFound:
		return "errors.not_found", "errors.page.not_found_desc"
	case http.StatusInternalServerError:
		return "errors.internal", "errors.page.internal_desc"
	case http.StatusForbidden:
		return "errors.forbidden", "errors.page.forbidden_desc"
	case http.StatusUnauthorized:
		return "errors.unauthorized", "errors.page.unauthorized_desc"
	case http.StatusBadRequest:
		return "errors.bad_request", "errors.page.bad_request_desc"
	case http.StatusServiceUnavailable:
		return "errors.service_unavailable", "errors.page.service_unavailable_desc"
	default:
		return "errors.default", "errors.page.default_desc"
	}
}

// writeHTMXError answers an HTMX request's error in the response itself: the
// client shows the body of an error response as its error toast, in the tab
// that made the request. A client error's own plain-text message (a
// translated i18n.Error such as a form state failure) is kept; anything else,
// and every server error, gets the translated description for the status so
// no internal detail reaches the page.
func writeHTMXError(w http.ResponseWriter, r *http.Request, captured *responseCapture) {
	message := ""
	if captured.status < http.StatusInternalServerError && strings.HasPrefix(captured.header.Get("Content-Type"), "text/plain") {
		message = strings.TrimSpace(captured.body.String())
	}
	if message == "" {
		_, descKey := errorMessageKeys(captured.status)
		message = errorPageDescription(r.Context(), descKey, captured.status)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(captured.status)
	_, _ = w.Write([]byte(message))
}

// renderErrorPage answers with the error page once it has rendered whole. One
// that fails or panics, such as an app's own error view or a hook in the
// document's head, gives a plain message instead of part of a page.
func renderErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, errorPage templ.Component) {
	var page bytes.Buffer
	if err := renderRecovering(r, root.StandaloneRoot(errorPage), &page); err != nil {
		if r.Context().Err() == nil {
			report.Errorf(r, "ErrorPages: rendering the error page failed: %w", err)
		}
		i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	if _, err := w.Write(page.Bytes()); err != nil {
		logger.Error("error_pages: failed to write the error page: " + err.Error())
	}
}

// renderRecovering renders component into page, a panic in it as an error.
func renderRecovering(r *http.Request, component templ.Component, page *bytes.Buffer) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = &report.Panic{Value: value, Stack: debug.Stack()}
		}
	}()
	return component.Render(r.Context(), page)
}

func errorPageDescription(ctx stdcontext.Context, key string, statusCode int) string {
	if key == "errors.page.default_desc" {
		return i18n.T(ctx, key, statusCode)
	}
	return i18n.T(ctx, key)
}

// responseCapture decides at WriteHeader time what happens to a response. An
// error status ErrorPages replaces is held back (its body is dropped, apart
// from a short message kept for HTMX); any other response is committed to the
// real writer and written through from then on, flushes included, so
// streaming responses work behind the middleware.
type responseCapture struct {
	http.ResponseWriter
	header        http.Header // headers the handler sets before the status is known
	status        int
	headerWritten bool
	intercepted   bool
	committed     bool
	body          bytes.Buffer // an intercepted response's message
}

// serve runs next. A panic in it becomes a 500 for the error page to replace,
// unless some of the response is already past ErrorPages: Recovery then
// answers it, or aborts the connection, as it does for any panic.
func (rc *responseCapture) serve(next http.Handler, r *http.Request) {
	defer func() {
		value := recover()
		if value == nil {
			return
		}
		if value == http.ErrAbortHandler {
			panic(value)
		}
		reported := reportPanic(r, value)
		if !rc.discardUnsent() {
			panic(reported)
		}
		dropHandlerHeaders(rc.header)
		rc.WriteHeader(http.StatusInternalServerError)
	}()
	next.ServeHTTP(rc, r)
}

func (rc *responseCapture) Header() http.Header {
	if rc.committed {
		return rc.ResponseWriter.Header()
	}
	return rc.header
}

func (rc *responseCapture) WriteHeader(statusCode int) {
	if rc.headerWritten || statusCode < http.StatusOK {
		return
	}
	rc.status = statusCode
	rc.headerWritten = true
	if interceptsStatus(statusCode, rc.header) {
		rc.intercepted = true
		return
	}
	rc.commit()
}

func (rc *responseCapture) Write(b []byte) (int, error) {
	if !rc.headerWritten {
		rc.WriteHeader(http.StatusOK)
	}
	if rc.intercepted {
		if room := maxErrorMessageBytes - rc.body.Len(); room > 0 {
			rc.body.Write(b[:min(len(b), room)])
		}
		return len(b), nil
	}
	return rc.ResponseWriter.Write(b)
}

// Flush sends what the handler has written so far. It commits a response
// that has not chosen a status yet, as http.ResponseWriter's Flush does.
func (rc *responseCapture) Flush() {
	if !rc.headerWritten {
		rc.WriteHeader(http.StatusOK)
	}
	if rc.intercepted {
		return
	}
	if flusher, ok := rc.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap gives http.ResponseController the underlying writer.
func (rc *responseCapture) Unwrap() http.ResponseWriter {
	return rc.ResponseWriter
}

// discardUnsent starts the response over when nothing the handler wrote has
// been sent: it was held here, or the writer beneath dropped it too.
func (rc *responseCapture) discardUnsent() bool {
	if rc.committed {
		if !discardUnsent(rc.ResponseWriter) {
			return false
		}
		// The committed headers already live on the writer beneath, those
		// describing the dropped body (its length) among them.
		committed := rc.ResponseWriter.Header()
		dropHandlerHeaders(committed)
		for key := range bodyHeaders {
			committed.Del(key)
		}
		rc.header = make(http.Header)
	}
	rc.committed = false
	rc.headerWritten = false
	rc.intercepted = false
	rc.status = http.StatusOK
	rc.body.Reset()
	return true
}

// commit copies the handler's headers to the real writer and sends the status.
func (rc *responseCapture) commit() {
	if rc.committed {
		return
	}
	rc.committed = true
	applyCapturedHeaders(rc.ResponseWriter.Header(), rc.header)
	if rc.headerWritten && rc.status != http.StatusOK {
		rc.ResponseWriter.WriteHeader(rc.status)
	}
}

// interceptsStatus reports whether ErrorPages replaces a response with this
// status. Validation responses (422 marked X-Iridium-Validation) carry field
// markup HTMX swaps into the form, so they pass through.
func interceptsStatus(statusCode int, header http.Header) bool {
	if statusCode < http.StatusBadRequest {
		return false
	}
	return statusCode != http.StatusUnprocessableEntity || header.Get("X-Iridium-Validation") != "true"
}

// applyCapturedHeaders replaces headers written by the inner response without
// discarding security and routing headers set by outer middleware.
func applyCapturedHeaders(dst, src http.Header) {
	for k, vv := range src {
		// Set-Cookie is additive. Outer middleware can establish security state
		// before an inner handler establishes an application session; replacing
		// the header would silently discard the earlier cookie.
		if http.CanonicalHeaderKey(k) == "Set-Cookie" {
			for _, v := range vv {
				dst.Add(k, v)
			}
			continue
		}
		dst.Del(k)
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// bodyHeaders describe a response's body, which an error page replaces.
var bodyHeaders = map[string]bool{
	"Content-Type":        true,
	"Content-Length":      true,
	"Content-Encoding":    true,
	"Content-Range":       true,
	"Content-Disposition": true,
	"Content-Language":    true,
	"Etag":                true,
	"Last-Modified":       true,
	"Accept-Ranges":       true,
}

// copyErrorHeaders keeps an intercepted error's headers on the page that
// replaces it, except those describing the body it no longer has.
func copyErrorHeaders(dst, src http.Header) {
	kept := make(http.Header, len(src))
	for k, vv := range src {
		if !bodyHeaders[http.CanonicalHeaderKey(k)] {
			kept[k] = vv
		}
	}
	applyCapturedHeaders(dst, kept)
}
