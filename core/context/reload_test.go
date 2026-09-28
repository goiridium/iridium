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
