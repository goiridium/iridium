package panel_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
)

// standaloneShellPanel serves a standalone feedback form beside a panel page.
func standaloneShellPanel(t *testing.T) *http.ServeMux {
	t.Helper()
	defaults.RegisterDefaultViews()
	previous := apptest.Config()
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	t.Cleanup(func() { apptest.SetConfig(previous) })

	feedback := form.New[standaloneFeedback](nil).
		Schema(fields.NewInput[standaloneFeedback]("Message").Label("Your message"))
	base := http.NewServeMux()
	panel.New(base).Path("admin").
		PanelMiddleware(middleware.Spa).
		PanelItems(pages.NewCustomPanelPage("Dashboard", "/dashboard")).
		StandalonePages(pages.NewStandaloneFormPage[standaloneFeedback]("Feedback", "feedback", feedback)).
		RegisterRoutes()
	return base
}

func contentNavigation(path, from string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Target", "#content")
	request.Header.Set("HX-Current-URL", "http://example.com"+from)
	return request
}

// A standalone page rendered its content straight into <body>: no
// notification stream, so a toast sent from its form never showed, and no
// #content, so ctx.Reload and the form's reload after submit failed with
// "htmx Target not found". It has both, as a panel page does.
func TestAStandalonePageHasTheNotificationStreamAndAContentArea(t *testing.T) {
	base := standaloneShellPanel(t)
	response := httptest.NewRecorder()
	base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/feedback", nil))
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "Your message") {
		t.Fatalf("GET /admin/feedback: status %d", response.Code)
	}
	for _, want := range []string{`x-data="global_sse"`, `data-sse-route="&#34;/admin/ir/sse&#34;"`, `id="content"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the standalone page lacks %s", want)
		}
	}
	if n := strings.Count(strings.ToLower(body), "<html"); n != 1 {
		t.Errorf("the standalone page has %d <html> elements, want 1", n)
	}
}

// The dialogs that forms and actions open are a panel's, and only a table page
// had them without one: a form that asks before it is saved did nothing. Every
// standalone page has them, around what a reload replaces.
func TestAStandalonePageHasTheDialogsOfAPanel(t *testing.T) {
	base := standaloneShellPanel(t)
	response := httptest.NewRecorder()
	base.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/feedback", nil))
	shown, err := goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, dialog := range []string{"#modal-content", "[data-iridium-dialog]"} {
		if all, replaced := shown.Find(dialog).Length(), shown.Find("#content "+dialog).Length(); all != 1 || replaced != 0 {
			t.Errorf("the page has %d of %s, %d of them in its content; want one around it", all, dialog, replaced)
		}
	}
}

// ctx.Reload asks the page the browser shows for its #content; a standalone
// page answers with that content alone, not a second document inside it.
func TestAStandalonePageAnswersAReloadWithItsContentAlone(t *testing.T) {
	base := standaloneShellPanel(t)
	response := httptest.NewRecorder()
	base.ServeHTTP(response, contentNavigation("/admin/feedback", "/admin/feedback"))
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "Your message") {
		t.Fatalf("reload: status %d, body %q", response.Code, body)
	}
	for _, unwanted := range []string{"<html", `x-data="global_sse"`, `id="content"`, `id="modal-content"`, "data-iridium-dialog"} {
		if strings.Contains(strings.ToLower(body), strings.ToLower(unwanted)) {
			t.Errorf("the reload's response has %s, so it would nest inside #content", unwanted)
		}
	}
}

// Arriving from another page through #content, a standalone page would sit
// inside the other page's chrome; it loads as a document of its own.
func TestAContentNavigationIntoAStandalonePageLoadsItWhole(t *testing.T) {
	base := standaloneShellPanel(t)
	response := httptest.NewRecorder()
	base.ServeHTTP(response, contentNavigation("/admin/feedback", "/admin/dashboard"))
	if got := response.Header().Get("HX-Redirect"); got != "/admin/feedback" {
		t.Fatalf("HX-Redirect %q, want /admin/feedback (status %d)", got, response.Code)
	}
	if response.Body.Len() != 0 {
		t.Errorf("a redirect has no body, got %q", response.Body.String())
	}
}
