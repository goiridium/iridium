package panel_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	pagepanel "github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/gorilla/sessions"
)

type standaloneFeedback struct {
	ID      uint
	Message string
}

// With Spa among the panel's middleware, as recommended, a standalone page
// (documented as rendering without the panel's chrome) came back as the
// panel's shell around a second <html> document. Spa now leaves a standalone
// page's response as the page rendered it.
func TestSpaLeavesStandalonePagesUnwrapped(t *testing.T) {
	defaults.RegisterDefaultViews()
	previous, previousStore := config.Config, auth.Store
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	t.Cleanup(func() { config.Config, auth.Store = previous, previousStore })

	feedback := form.NewForm[standaloneFeedback](nil).
		Schema(components.NewInputResolvable[standaloneFeedback, string]("Message").Label("Your message"))
	base := http.NewServeMux()
	panel.NewPanel(base).Path("admin").
		PanelMiddleware(middleware.Spa).
		PanelItems(pagepanel.NewCustomPanelPage("Dashboard", "/dashboard")).
		StandalonePages(pagepanel.NewFormPage[standaloneFeedback]("Feedback", "feedback", feedback)).
		RegisterRoutes()

	response := httptest.NewRecorder()
	base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/feedback", nil))
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "Your message") {
		t.Fatalf("GET /admin/feedback: status %d", response.Code)
	}
	if n := strings.Count(strings.ToLower(body), "<html"); n != 1 {
		t.Fatalf("the standalone page has %d <html> elements, want 1: the panel shell wrapped it", n)
	}
}
