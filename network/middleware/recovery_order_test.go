package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/i18n"
)

// RecoveryMiddleware added with AppendPanelMiddleware runs inside the panel's
// Compression, Spa and ErrorPages. What a handler wrote before panicking is
// still held there, unsent, so the panic must get the panel's 500 rather than
// an aborted connection. Once part of a compressed body has gone out, the
// connection is still aborted.
func TestRecoveryInsideThePanelMiddlewareAnswersWith500(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	cases := []struct {
		name      string
		htmx      bool
		written   string
		wantAbort bool
	}{
		{"full page", false, "<p>partial</p>", false},
		{"full page over the compression buffer", false, strings.Repeat("<p>partial</p>", 60), false},
		{"HTMX fragment", true, "<p>partial</p>", false},
		{"HTMX fragment already compressed", true, strings.Repeat("<p>partial</p>", 60), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := Compression(Spa(ErrorPages(RecoveryMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte(c.written))
				panic("renderer failed")
			})))))
			request := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
			request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Panel, &panel.Panel{}))
			request.Header.Set("Accept-Encoding", "gzip")
			if c.htmx {
				request.Header.Set("HX-Request", "true")
			}
			recorder := httptest.NewRecorder()

			aborted := func() (aborted bool) {
				defer func() {
					if recovered := recover(); recovered != nil {
						if recovered != http.ErrAbortHandler {
							panic(recovered)
						}
						aborted = true
					}
				}()
				handler.ServeHTTP(recorder, request)
				return false
			}()

			if aborted != c.wantAbort {
				t.Fatalf("connection aborted: %v, want %v (status %d)", aborted, c.wantAbort, recorder.Code)
			}
			if c.wantAbort {
				return
			}
			if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "partial") {
				t.Fatalf("status %d, body %q; want the panel's 500 without the partial output", recorder.Code, recorder.Body.String())
			}
			if c.htmx && recorder.Body.String() != i18n.T("errors.page.internal_desc") {
				t.Errorf("HTMX body %q, want the translated description", recorder.Body.String())
			}
		})
	}
}
