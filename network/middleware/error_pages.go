package middleware

import (
	"bytes"
	stdcontext "context"
	"net/http"

	"github.com/a-h/templ"
	context2 "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/i18n"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/view/root"
)

// ErrorPages middleware intercepts error responses and replaces them with custom pages
func ErrorPages(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Wrap") == "false" {
				next.ServeHTTP(w, r)
				return
			}

			// Capture the response
			captured := &responseCapture{
				ResponseWriter: w,
				body:           &bytes.Buffer{},
				status:         http.StatusOK, // Default to 200
				headerWritten:  false,
				header:         make(http.Header), // separate header map
			}

			// Call the next handler
			next.ServeHTTP(captured, r)

			// Validation responses contain field markup that HTMX needs to swap into the form.
			if captured.status == http.StatusUnprocessableEntity && captured.header.Get("X-Iridium-Validation") == "true" {
				writeCapturedResponse(w, captured)
				return
			}

			// Handle different error status codes
			switch captured.status {
			case http.StatusNotFound:
				comp, err := bootstrap.ResolveStaticView(views.ErrorNotFoundView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusForbidden:
				comp, err := bootstrap.ResolveStaticView(views.ErrorForbiddenPageView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusUnauthorized:
				comp, err := bootstrap.ResolveStaticView(views.ErrorUnauthorizedView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusBadRequest:
				comp, err := bootstrap.ResolveStaticView(views.ErrorBadRequestView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusServiceUnavailable:
				comp, err := bootstrap.ResolveStaticView(views.ErrorServiceUnavailableView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusInternalServerError:
				comp, err := bootstrap.ResolveStaticView(views.ErrorInternalServerErrorView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return

			}
			// Fallback page for other errors.
			if captured.status > 400 {
				comp, err := bootstrap.ResolveStaticView(views.ErrorInternalServerErrorView)
				if err != nil {
					i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			}

			writeCapturedResponse(w, captured)
		},
	)
}

func handleErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, errorPage templ.Component) {
	if r.Header.Get("HX-Request") == "true" {
		titleKey := ""
		descKey := ""

		switch statusCode {
		case http.StatusNotFound:
			titleKey = "errors.not_found"
			descKey = "errors.page.not_found_desc"
		case http.StatusInternalServerError:
			titleKey = "errors.internal"
			descKey = "errors.page.internal_desc"
		case http.StatusForbidden:
			titleKey = "errors.forbidden"
			descKey = "errors.page.forbidden_desc"
		case http.StatusUnauthorized:
			titleKey = "errors.unauthorized"
			descKey = "errors.page.unauthorized_desc"
		case http.StatusBadRequest:
			titleKey = "errors.bad_request"
			descKey = "errors.page.bad_request_desc"
		case http.StatusServiceUnavailable:
			titleKey = "errors.service_unavailable"
			descKey = "errors.page.service_unavailable_desc"
		default:
			titleKey = "errors.default"
			descKey = "errors.page.default_desc"
		}

		title := i18n.T(r.Context(), titleKey)
		desc := errorPageDescription(r.Context(), descKey, statusCode)

		ctx := context2.NewContext(r, w)
		notification.New(title).
			Description(desc).
			Position(notification.TopRight).
			Type(notification.Danger).Send(&ctx)

		w.WriteHeader(statusCode)
		return
	}

	// Regular (non-HTMX) request → render full error page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	rootComponent := root.ExternalRoot(errorPage)
	if err := rootComponent.Render(r.Context(), w); err != nil {
		logger.Error("error_pages: failed to render error page: " + err.Error())
	}
}

func errorPageDescription(ctx stdcontext.Context, key string, statusCode int) string {
	if key == "errors.page.default_desc" {
		return i18n.T(ctx, key, statusCode)
	}
	return i18n.T(ctx, key)
}

func writeCapturedResponse(w http.ResponseWriter, captured *responseCapture) {
	applyCapturedHeaders(w.Header(), captured.header)

	if captured.headerWritten && captured.status != http.StatusOK {
		w.WriteHeader(captured.status)
	}

	if captured.body.Len() > 0 {
		_, _ = w.Write(captured.body.Bytes())
	}
}

type responseCapture struct {
	http.ResponseWriter
	body          *bytes.Buffer
	status        int
	headerWritten bool
	header        http.Header // separate header map to avoid mutating the real writer
}

func (rc *responseCapture) Write(b []byte) (int, error) {
	// If WriteHeader hasn't been called yet, mark as 200
	if !rc.headerWritten {
		rc.WriteHeader(http.StatusOK)
	}
	return rc.body.Write(b)
}

func (rc *responseCapture) WriteHeader(statusCode int) {
	if !rc.headerWritten {
		rc.status = statusCode
		rc.headerWritten = true
	}
}

func (rc *responseCapture) Header() http.Header {
	return rc.header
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
