package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/logger"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/view/layout"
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
			// Serve static files normally
			if strings.Contains(r.URL.Path, ".") {
				next.ServeHTTP(w, r)
				return
			}

			panelValue := r.Context().Value(ctxkeys.Panel)
			if panelValue == nil {
				next.ServeHTTP(w, r)
				return
			}
			p := panelValue.(*panel.Panel)

			if r.Header.Get("HX-Request") == "true" {
				logger.Debug("HTMX request")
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

func WrapContent(next http.Handler, w http.ResponseWriter, r *http.Request, p *panel.Panel) {
	captured := &responseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		status:         http.StatusOK,
	}

	next.ServeHTTP(captured, r)
	if captured.status == http.StatusOK {
		if w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}

		contentComponent := templ.ComponentFunc(
			func(ctx context.Context, w io.Writer) error {
				_, err := w.Write(captured.body.Bytes())
				return err
			},
		)

		rootWithContent := layout.AppRoot(p.Resolve(w, r), contentComponent)

		if err := rootWithContent.Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		w.WriteHeader(captured.status)
		if _, err := w.Write(captured.body.Bytes()); err != nil {
			http.Error(w, "Failed to write response", http.StatusInternalServerError)
		}
	}
}
