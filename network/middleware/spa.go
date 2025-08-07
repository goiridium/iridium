package middleware

import (
	"bytes"
	"context"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/core/registry"
	"github.com/asosick/iridium/network/helpers"
	"github.com/asosick/iridium/view/layout"
	"io"
	"net/http"
	"strings"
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

func Spa(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve static files normally
		if strings.Contains(r.URL.Path, ".") {
			next.ServeHTTP(w, r)
			return
		}

		// Handle admin routes
		panelSegment := helpers.GetFirstSegment(r)
		panel, found := registry.Registry.GetPanel(panelSegment)
		if !found {
			next.ServeHTTP(w, r)
			return
		}

		// If the path is exactly /admin (with or without trailing slash), skip wrapping
		if r.URL.Path == "/"+panelSegment || r.URL.Path == "/"+panelSegment+"/" {
			next.ServeHTTP(w, r)
			return
		}

		if r.Header.Get("HX-Request") == "true" {
			next.ServeHTTP(w, r)
			return
		} else {
			WrapContent(next, w, r, panel)
			return
		}

		// For any other path, serve normally or 404
		next.ServeHTTP(w, r)
	})
}

func WrapContent(next http.Handler, w http.ResponseWriter, r *http.Request, panel *panel.Panel) {
	// For non-HX requests (like refresh), capture the response and wrap it
	captured := &responseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		status:         http.StatusOK,
	}

	next.ServeHTTP(captured, r)

	// If the response was successful, wrap it in the Root template
	if captured.status == http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		// Create a custom component that renders the captured content
		contentComponent := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := w.Write(captured.body.Bytes())
			return err
		})

		// Create a modified Root template that uses the captured content
		rootWithContent := layout.AppRoot(panel, contentComponent)

		if err := rootWithContent.Render(context.Background(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// If not successful, write the original response
		w.WriteHeader(captured.status)
		w.Write(captured.body.Bytes())
	}
	return
}
