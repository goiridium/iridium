package middleware

import (
	"bytes"
	"context"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/view/layout"
	"github.com/asosick/iridium/view/pages"
	"net/http"
)

// ErrorPages middleware intercepts error responses and replaces them with custom pages
func ErrorPages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			handleErrorPage(w, r, captured.status, pages.NotFoundPage())
			return
		case http.StatusInternalServerError:
			handleErrorPage(w, r, captured.status, pages.InternalServerErrorPage())
			return
		case http.StatusForbidden:
			handleErrorPage(w, r, captured.status, pages.ForbiddenPage())
			return
		case http.StatusUnauthorized:
			handleErrorPage(w, r, captured.status, pages.UnauthorizedPage())
			return
		case http.StatusBadRequest:
			handleErrorPage(w, r, captured.status, pages.BadRequestPage())
			return
		case http.StatusServiceUnavailable:
			handleErrorPage(w, r, captured.status, pages.ServiceUnavailablePage())
			return
		}
		// Fallback page for other errors.
		if captured.status > 400 {
			handleErrorPage(w, r, captured.status, pages.InternalServerErrorPage())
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
	})
}

func handleErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, errorPage templ.Component) {
	if r.Header.Get("HX-Request") == "true" {
		// For HTMX requests, prefer redirect header only
		w.Header().Set("HX-Redirect", "/error/"+http.StatusText(statusCode))
		w.WriteHeader(statusCode)
		return
	}

	// Reset content-type for the error page and write status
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
