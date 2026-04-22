package middleware

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/a-h/templ"
	context2 "github.com/iridiumgo/iridium/core/context"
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

			// Handle different error status codes
			switch captured.status {
			case http.StatusNotFound:
				comp, err := bootstrap.ResolveStaticView(views.ErrorNotFoundView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusForbidden:
				comp, err := bootstrap.ResolveStaticView(views.ErrorForbiddenPageView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusUnauthorized:
				comp, err := bootstrap.ResolveStaticView(views.ErrorUnauthorizedView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusBadRequest:
				comp, err := bootstrap.ResolveStaticView(views.ErrorBadRequestView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			case http.StatusServiceUnavailable:
				comp, err := bootstrap.ResolveStaticView(views.ErrorServiceUnavailableView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
			case http.StatusInternalServerError:
				comp, err := bootstrap.ResolveStaticView(views.ErrorInternalServerErrorView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return

			}
			// Fallback page for other errors.
			if captured.status > 400 {
				comp, err := bootstrap.ResolveStaticView(views.ErrorInternalServerErrorView)
				if err != nil {
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}
				handleErrorPage(w, r, captured.status, comp)
				return
			}

			// Copy captured headers to the real writer, replacing existing keys (preserves multi-value headers correctly)
			applyCapturedHeaders(w.Header(), captured.header)

			// Write status if explicitly set to non-200
			if captured.headerWritten && captured.status != http.StatusOK {
				w.WriteHeader(captured.status)
			}

			// Write body
			if captured.body.Len() > 0 {
				_, _ = w.Write(captured.body.Bytes())
			}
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

		title := i18n.T(titleKey)
		desc := i18n.T(descKey)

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
	if err := rootComponent.Render(context.Background(), w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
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

func (rc *responseCapture) Flush() {
	if f, ok := rc.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (rc *responseCapture) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := rc.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, errors.New("responseCapture: underlying writer does not implement http.Hijacker")
}

// applyCapturedHeaders overwrites dst with contents of src, preserving multi-value headers like Set-Cookie.
func applyCapturedHeaders(dst, src http.Header) {
	// Clear existing keys in dst to avoid duplication
	for k := range dst {
		dst.Del(k)
	}
	// Copy all values from src
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
