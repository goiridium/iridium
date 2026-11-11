package context

import (
	stdcontext "context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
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

// Without HX-Current-Url (a client that doesn't send it), Reload and
// HardReload sent the browser to the action's own POST route, which answers
// a GET with 405. They reload the page the form was on, from this site's
// Referer; another site's Referer is ignored.
func TestReloadWithoutHXCurrentURLUsesThisSitesReferer(t *testing.T) {
	reload := func(referer string, hard bool) string {
		request := httptest.NewRequest(http.MethodPost, "/header-actions/export", nil)
		request.Header.Set("Referer", referer)
		request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
		recorder := httptest.NewRecorder()
		ctx := NewContext(request, recorder)
		if hard {
			ctx.HardReload()
		} else {
			ctx.Reload()
		}
		return recorder.Header().Get("Location")
	}
	for _, hard := range []bool{false, true} {
		if got := reload("http://example.com/admin/orders?search=ann", hard); got != "/admin/orders?search=ann" {
			t.Errorf("hard %t: redirected to %q, want the Referer's page", hard, got)
		}
		if got := reload("http://elsewhere.test/admin/orders", hard); got != "/admin/header-actions/export" {
			t.Errorf("hard %t: another site's Referer gave %q", hard, got)
		}
	}
}

// HXRedirect swaps #content, but a standalone page has no panel chrome to
// keep, and the page it goes to may be a panel page that renders only its
// content: from a standalone page it loads the URL as a full page.
func TestHXRedirectFromAStandalonePageLoadsAFullPage(t *testing.T) {
	for name, tc := range map[string]struct {
		standalone bool
		redirect   string
		location   bool
	}{
		"panel page":      {false, "", true},
		"standalone page": {true, "/admin/dashboard", false},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/feedback/form/action", nil)
			request.Header.Set("HX-Request", "true")
			parent := stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin")
			if tc.standalone {
				parent = stdcontext.WithValue(parent, ctxkeys.StandalonePage, true)
			}
			response := httptest.NewRecorder()
			ctx := NewContext(request.WithContext(parent), response)

			ctx.HXRedirect("/dashboard")

			if got := response.Header().Get("HX-Redirect"); got != tc.redirect {
				t.Errorf("HX-Redirect %q, want %q", got, tc.redirect)
			}
			if got := response.Header().Get("HX-Location") != ""; got != tc.location {
				t.Errorf("HX-Location set %v, want %v", got, tc.location)
			}
		})
	}
}
