package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/view/root/app"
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

// Spa is a middleware function that will permits HTMX requests & wrap full page reloads in content.
func Spa(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "HX-Request")

			// Serve static files normally
			if strings.Contains(r.URL.Path, ".") || strings.HasSuffix(r.URL.Path, routes.FormFileUploadRoute) {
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
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if r.Header.Get("Wrap") == "false" {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("HX-Request") == "true" {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("Accept") == "application/json" || strings.Contains(
				r.Header.Get("Accept"), "application/json",
			) {
				next.ServeHTTP(w, r)
				return
			}

			// For full page requests (browser refresh, direct URL entry), wrap the content
			WrapContent(next, w, r, p)
		},
	)
}

// WrapContent will only wrap the content that is marked text/html that was not requested by HTMX
// Everything else is passed through with modification
func WrapContent(next http.Handler, w http.ResponseWriter, r *http.Request, p *panel.Panel) {
	captured := &responseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		status:         http.StatusOK,
	}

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
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// If the status was not OK (e.g., 404, 500), pass through the error page/text
		w.WriteHeader(captured.status)
		if _, err := w.Write(captured.body.Bytes()); err != nil {
			http.Error(w, "Failed to write response", http.StatusInternalServerError)
		}
	}
}
