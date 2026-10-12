package context

import (
	stdcontext "context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

// A panel serves its routes with its prefix stripped from the path. A plain
// (non-HTMX) form post that calls Reload must be sent back to the page it came
// from, inside the panel, not to the stripped path outside it.
func TestReloadKeepsThePanelPrefix(t *testing.T) {
	var location, hxLocation string
	handler := http.StripPrefix("/admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := NewContext(r, w)
		ctx.Reload()
		location = w.Header().Get("Location")
		hxLocation = w.Header().Get("HX-Location")
	}))
	mount := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// What a panel's mount handler adds before stripping its prefix.
		handler.ServeHTTP(w, r.WithContext(stdcontext.WithValue(r.Context(), ctxkeys.PanelPath, "/admin")))
	})

	mount.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/settings?tab=mail", nil))
	if location != "/admin/settings?tab=mail" {
		t.Errorf("non-HTMX Reload redirected to %q, want /admin/settings?tab=mail", location)
	}

	htmx := httptest.NewRequest(http.MethodPost, "/admin/settings", nil)
	htmx.Header.Set("HX-Request", "true")
	mount.ServeHTTP(httptest.NewRecorder(), htmx)
	var target map[string]string
	if err := json.Unmarshal([]byte(hxLocation), &target); err != nil || target["path"] != "/admin/settings" {
		t.Errorf("HTMX Reload without HX-Current-URL sent HX-Location %q, want path /admin/settings", hxLocation)
	}
}

// HardReload redirected to the request's own URL. From an action that is the
// action's POST route (/admin/header-actions/export), which answers a GET
// with 405. It reloads the page the action was clicked on, as Reload does.
func TestHardReloadFromAnActionReloadsItsPage(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/header-actions/export", nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://example.com/admin/orders?search=ann")
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	recorder := httptest.NewRecorder()
	ctx := NewContext(request, recorder)
	ctx.HardReload()

	if got := recorder.Header().Get("HX-Redirect"); got != "http://example.com/admin/orders?search=ann" {
		t.Fatalf("HardReload redirected to %q, want the page the action was clicked on", got)
	}
}
