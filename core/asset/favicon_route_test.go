package asset

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

// An app that serves its own /favicon.ico on the mux it gives Iridium, as
// many Go apps do, and registers no favicon: Iridium's routes took the URL
// anyway, to answer 404 there, and the mux panicked over the two patterns as
// the app started. One whose file server at / holds a favicon.ico got the
// 404, as the longer pattern wins. A favicon registered with Favicon is still
// served there.
func TestTheFaviconRouteIsLeftToAnAppThatRegistersNone(t *testing.T) {
	reg.mu.Lock()
	previous := reg.favicon
	reg.favicon = nil
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.favicon = previous
		reg.mu.Unlock()
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("the app's own"))
	})
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("mounting Iridium's routes beside the app's favicon panicked: %v", recovered)
			}
		}()
		RegisterRoutes(mux)
	}()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if got := rec.Body.String(); got != "the app's own" {
		t.Fatalf("/favicon.ico answered %d %q, want the app's own", rec.Code, got)
	}

	files := http.NewServeMux()
	files.Handle("/", http.FileServerFS(fstest.MapFS{"favicon.ico": &fstest.MapFile{Data: []byte("from the app's files")}}))
	RegisterRoutes(files)
	rec = httptest.NewRecorder()
	files.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if got := rec.Body.String(); got != "from the app's files" {
		t.Fatalf("/favicon.ico beside the app's file server answered %d %q, want the app's file", rec.Code, got)
	}

	Favicon(fstest.MapFS{"favicon.svg": &fstest.MapFile{Data: []byte("<svg/>")}}, "favicon.svg")
	registered := http.NewServeMux()
	RegisterRoutes(registered)
	rec = httptest.NewRecorder()
	registered.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "<svg/>" {
		t.Fatalf("a registered favicon: %d %q, want the file", rec.Code, rec.Body.String())
	}
}
