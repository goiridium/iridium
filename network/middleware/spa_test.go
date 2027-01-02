package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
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

// exportServer serves a panel with the middleware a new app has, and export
// as a route of its orders page's own.
func exportServer(t *testing.T, export http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	panel.New(mux).ID("admin").Path("admin").
		Middleware(Recovery, SecurityHeaders, CSRF).
		PanelMiddleware(Compression, Spa, ErrorPages).
		PanelItems(pages.NewCustomPanelPage("Orders", "/orders").CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /export", export)
		})).
		RegisterRoutes()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// followExportLink asks for the export as a click on a link to it does, and
// gives up when nothing has come back after wait.
func followExportLink(t *testing.T, server *httptest.Server, wait time.Duration) *http.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/admin/orders/export", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("the export wasn't answered: %v", err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

// Spa kept a file back until its handler had written all of it, as it does a
// page: an export filled the server's memory, and the browser heard nothing
// until it was ready. WebKit answers none of a page's other requests in that
// time, so the page an export was started from stood still.
func TestAFileIsSentAsItIsWritten(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, disposition string
		flush                          bool
	}{
		{name: "export", contentType: "text/csv", disposition: `attachment; filename="orders.csv"`},
		{name: "archive", contentType: "application/zip", disposition: `Attachment; filename="orders.zip"`},
		{name: "download without a type", disposition: "attachment"},
		{name: "page to save", contentType: "text/html; charset=utf-8", disposition: `attachment; filename="invoice.html"`},
		{name: "file shown in the browser, flushed", contentType: "application/pdf", flush: true},
		{name: "text shown in the browser, flushed", contentType: "text/plain", disposition: `inline; filename="log.txt"`, flush: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recordReports(t)
			arrived := make(chan struct{})
			server := exportServer(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				if tc.disposition != "" {
					w.Header().Set("Content-Disposition", tc.disposition)
				}
				_, _ = io.WriteString(w, "first half, ")
				if tc.flush {
					w.(http.Flusher).Flush()
				}
				select {
				case <-arrived:
				case <-r.Context().Done():
				}
				_, _ = io.WriteString(w, "second half")
			})

			response := followExportLink(t, server, 10*time.Second)
			first := make([]byte, len("first half, "))
			if _, err := io.ReadFull(response.Body, first); err != nil {
				t.Fatalf("the first half didn't arrive while the file was being written: %v", err)
			}
			close(arrived)
			rest, err := io.ReadAll(response.Body)
			if got := string(first) + string(rest); err != nil || got != "first half, second half" {
				t.Errorf("got %q (%v), want the file as it was written", got, err)
			}
			if got := response.Header.Get("Content-Disposition"); response.StatusCode != http.StatusOK || got != tc.disposition {
				t.Errorf("status %d, Content-Disposition %q; want 200 and %q", response.StatusCode, got, tc.disposition)
			}
		})
	}
}

// A page waits for the panel around it, whatever its handler flushes.
func TestAFlushedPageStillGetsThePanel(t *testing.T) {
	recordReports(t)
	server := exportServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<p>first half</p>")
		w.(http.Flusher).Flush()
		_, _ = io.WriteString(w, "<p>second half</p>")
	})
	body, err := io.ReadAll(followExportLink(t, server, time.Minute).Body)
	page := strings.TrimSpace(string(body))
	if err != nil || !strings.HasPrefix(page, "<!doctype html>") || !strings.HasSuffix(page, "</html>") ||
		!strings.Contains(page, "<p>first half</p><p>second half</p>") {
		t.Errorf("read error %v, page %.300q; want both halves inside the panel", err, page)
	}
}

// An export that fails before it has written anything gets the error page any
// other request does. One that fails later has started in the browser, which
// must see it fail: its connection is cut, as a file that just ended there
// would pass for a whole one. A handler can ask for that itself.
func TestAnExportThatFails(t *testing.T) {
	const row = "1,Ada,12.50\n"
	const toSave = `attachment; filename="orders.csv"`
	for _, tc := range []struct {
		name, disposition, written string
		failure                    any
		started                    bool
	}{
		{name: "before its first row", disposition: toSave},
		{name: "after a row", disposition: toSave, written: row, started: true},
		{name: "after many rows", disposition: toSave, written: strings.Repeat(row, 20_000), started: true},
		{name: "and says so", disposition: toSave, written: row, failure: http.ErrAbortHandler, started: true},
		// Compression still holds the start of a file that isn't to be saved.
		{name: "after a row shown in the browser", written: row},
	} {
		t.Run(tc.name, func(t *testing.T) {
			failure, wantReports := tc.failure, 0
			if failure == nil {
				failure, wantReports = "the database went away", 1
			}
			reports := recordReports(t)
			server := exportServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/csv")
				if tc.disposition != "" {
					w.Header().Set("Content-Disposition", tc.disposition)
				}
				if tc.written != "" {
					_, _ = io.WriteString(w, tc.written)
				}
				panic(failure)
			})
			response := followExportLink(t, server, time.Minute)
			body, err := io.ReadAll(response.Body)
			server.Close()

			if tc.started {
				if err == nil || response.StatusCode != http.StatusOK {
					t.Errorf("status %d, read error %v, %d bytes; want a download that fails", response.StatusCode, err, len(body))
				}
			} else if err != nil || response.StatusCode != http.StatusInternalServerError ||
				response.Header.Get("Content-Disposition") != "" || !strings.Contains(string(body), i18n.T("errors.page.internal_desc")) {
				t.Errorf("status %d, read error %v, Content-Disposition %q, body %.200q; want the error page",
					response.StatusCode, err, response.Header.Get("Content-Disposition"), body)
			}
			if len(*reports) != wantReports {
				t.Errorf("reported %v, want %d reports", *reports, wantReports)
			}
		})
	}
}
