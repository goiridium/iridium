// E2E test server - serves the basic_app integration panel on port 8787.
// Used exclusively by Playwright tests. Not for production.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults/hooks"
	iridiumconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/network/sse"
	"github.com/iridiumgo/iridium/test/e2e/server/resources"
)

const port = "8787"

func main() {
	// Silence debug logs so Playwright's webServer stdout check works cleanly
	logger.SetLevel(logger.LevelFromString("error"))

	mux := http.NewServeMux()

	db := resources.InitDB()
	gormdriver.SetGlobalDB(db)

	cfg := iridiumconfig.NewIridiumConfig()
	cfg.AppName = "Iridium E2E"
	// Test-only keys - never use in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "dGVzdC1lbmMta2V5LWZvcnRlc3Q="
	cfg.AppEnv = "test"
	testFilesRoot := filepath.Join(os.TempDir(), "iridium-e2e-files")
	if err := os.RemoveAll(testFilesRoot); err != nil {
		log.Fatal(err)
	}
	cfg.RootFileStoragePath = filepath.Join(testFilesRoot, "storage")
	cfg.RootFileTempStoragePath = filepath.Join(testFilesRoot, "tmp")

	iridium.NewIridiumApp(cfg).
		RegisterPanels(newTestPanel(mux)).
		Initialize(mux)

	// Example: register custom view hooks.
	// NewIridiumApp registers all hooks with NopComponent (renders nothing),
	// so any RegisterStaticView call after it will override the default.
	//
	// In a real app these would be proper templ components defined in a .templ file.
	// Here we use templ.ComponentFunc so no code generation step is required.

	// Page-level header - spans the full body, outside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.RootTop, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<header style="background:#1e293b;color:#e2e8f0;padding:.75rem 1.5rem;font-size:.875rem;border-bottom:1px solid #334155;">Custom Page Header</header>`)
		return err
	}))

	// Page-level footer - spans the full body, outside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.RootBottom, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<footer style="background:#1e293b;color:#94a3b8;padding:.75rem 1.5rem;font-size:.75rem;border-top:1px solid #334155;text-align:center;">Custom Page Footer</footer>`)
		return err
	}))

	// Content-area header - sits at the top of the main content section, inside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.ContentTop, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div style="padding:.5rem 1rem;background:#0f172a;color:#94a3b8;font-size:.75rem;border-bottom:1px solid #1e293b;">Content Area Header</div>`)
		return err
	}))

	// Content-area footer - sits at the bottom of the main content section, inside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.ContentBottom, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div style="padding:.5rem 1rem;background:#0f172a;color:#94a3b8;font-size:.75rem;border-top:1px solid #1e293b;">Content Area Footer</div>`)
		return err
	}))

	// Test-only helper: POST /e2e/notify?type=success&title=Hello&description=World
	// Reads the ir-anon-id session cookie and dispatches an SSE notification to
	// that anonymous session so Playwright can verify the toast UI.
	mux.HandleFunc("POST /e2e/notify", handleTestNotify)

	addr := ":" + port
	fmt.Printf("E2E test server listening on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// handleTestNotify sends a notification directly to the anonymous SSE session
// identified by the ir-anon-id cookie.  Query params:
//
//	type        - success | danger | warning | info  (default: info)
//	title       - notification title (default: "Test Notification")
//	description - optional description
//	timeout     - timeout in ms (default: 30000 so Playwright has time to assert)
func handleTestNotify(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("ir-anon-id")
	if err != nil || cookie.Value == "" {
		http.Error(w, "ir-anon-id cookie not found", http.StatusBadRequest)
		return
	}
	sessionID := cookie.Value

	q := r.URL.Query()
	title := q.Get("title")
	if title == "" {
		title = "Test Notification"
	}
	description := q.Get("description")
	timeoutMs := 30_000 // long timeout so Playwright can assert before it vanishes

	n := notification.New(title).Description(description).TimeoutMs(timeoutMs)

	switch q.Get("type") {
	case "success":
		n.Success()
	case "danger":
		n.Danger()
	case "warning":
		n.Warning()
	default:
		n.Info()
	}

	cmd := notification.GenerateNotifyCmd(n)
	sse.GlobalBroker.SendToSession(sessionID, "notify", cmd)
	w.WriteHeader(http.StatusNoContent)
}

func newTestPanel(mux *http.ServeMux) *panel.Panel {
	return panel.NewPanel(mux).
		ID("test").
		Path("test").
		NavStyle(panel.NavLeft).
		Resources(resources.NewCityResource()).
		PanelPages().
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}
