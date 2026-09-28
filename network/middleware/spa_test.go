package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
)

// A panel page whose record key has a dot in it (an email address, a
// version) is a page, not a static file: on a full navigation it goes through
// the page wrapping and is not cacheable.
func TestSpaTreatsADottedRecordPathAsAPage(t *testing.T) {
	for _, path := range []string{"/admin/users/a.b@example.com", "/admin/releases/v1.2"} {
		wrapped := false
		handler := Spa(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			wrapped = isSpaCaptureWriter(w)
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("not html, so passed through unwrapped"))
		}))
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Panel, &panel.Panel{}))
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if !wrapped || recorder.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: went through page wrapping %v, Cache-Control %q; want a page (wrapped, no-store)", path, wrapped, recorder.Header().Get("Cache-Control"))
		}
	}
}
