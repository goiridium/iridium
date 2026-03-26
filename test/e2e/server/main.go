// E2E test server — serves the basic_app integration panel on port 8787.
// Used exclusively by Playwright tests. Not for production.
package main

import (
	"fmt"
	"log"
	"net/http"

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
	// Test-only keys — never use in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "dGVzdC1lbmMta2V5LWZvcnRlc3Q="
	cfg.AppEnv = "test"

	iridium.NewIridiumApp(cfg).
		RegisterPanels(newTestPanel(mux)).
		Initialize(mux)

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
//	type        — success | danger | warning | info  (default: info)
//	title       — notification title (default: "Test Notification")
//	description — optional description
//	timeout     — timeout in ms (default: 30000 so Playwright has time to assert)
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
			middleware.Spa,
			middleware.ErrorPages,
		)
}
