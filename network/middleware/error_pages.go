package middleware

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/view/layout"
)

// ErrorPages middleware intercepts error responses and replaces them with custom pages
func ErrorPages(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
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
			case http.StatusInternalServerError:
				comp, err := bootstrap.ResolveStaticView(views.ErrorInternalServerErrorView)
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
		var title, desc string

		switch statusCode {
		case http.StatusNotFound:
			title = "Page not found"
			desc = "The page you're looking for doesn't exist or may have been moved."
		case http.StatusInternalServerError:
			title = "Something went wrong"
			desc = "An unexpected error occurred on our end. Please try again later."
		case http.StatusForbidden:
			title = "Access denied"
			desc = "You don't have permission to view this page."
		case http.StatusUnauthorized:
			title = "Unauthorized"
			desc = "You need to log in to access this page."
		case http.StatusBadRequest:
			title = "Bad request"
			desc = "Your request was invalid or malformed."
		case http.StatusServiceUnavailable:
			title = "Service unavailable"
			desc = "The service is temporarily unavailable. Please try again later."
		default:
			title = "Error"
			desc = fmt.Sprintf("Something went wrong (error %d).", statusCode)
		}

		notification.Notify(
			w,
			notification.NewNotification(title).
				Position(notification.TopRight).
				Description(desc).
				Type(notification.Danger),
		)

		w.WriteHeader(statusCode)
		return
	}

	// Regular (non-HTMX) request → render full error page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	root := layout.ExternalRoot(errorPage)
	if err := root.Render(context.Background(), w); err != nil {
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
