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

// Headers a handler set for the response it did not finish must not go out
// with the 500: htmx would still follow HX-Redirect and fire HX-Trigger's
// success toast, and Content-Disposition would name a file that is not there.
func TestRecoveryDropsTheHeadersOfTheUnfinishedResponse(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("HX-Trigger", `{"notify":{"message":"Saved"}}`)
		w.Header().Set("HX-Redirect", "/admin/orders/7")
		w.Header().Set("Content-Disposition", `attachment; filename="orders.csv"`)
		_, _ = w.Write([]byte("<p>partial</p>"))
		panic("export failed")
	})
	cases := []struct {
		name  string
		chain http.Handler
		htmx  []bool
	}{
		{"Recovery outside", RecoveryMiddleware(Compression(Spa(ErrorPages(handler)))), []bool{false, true}},
		{"Recovery inside ErrorPages", Compression(Spa(ErrorPages(RecoveryMiddleware(handler)))), []bool{false, true}},
		// An HTMX response here is written straight out, so it is aborted.
		{"Recovery inside Spa, no ErrorPages", Spa(RecoveryMiddleware(handler)), []bool{false}},
	}
	for _, c := range cases {
		name, chain := c.name, c.chain
		for _, htmx := range c.htmx {
			request := httptest.NewRequest(http.MethodPost, "/admin/orders/export", nil)
			request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Panel, &panel.Panel{}))
			request.Header.Set("Accept-Encoding", "gzip")
			if htmx {
				request.Header.Set("HX-Request", "true")
			}
			recorder := httptest.NewRecorder()
			chain.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusInternalServerError {
				t.Errorf("%s, htmx=%v: status %d, want 500", name, htmx, recorder.Code)
			}
			for _, header := range []string{"HX-Trigger", "HX-Redirect", "Content-Disposition"} {
				if value := recorder.Header().Get(header); value != "" {
					t.Errorf("%s, htmx=%v: the 500 carries %s: %q", name, htmx, header, value)
				}
			}
		}
	}
}
