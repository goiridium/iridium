package panel

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/routes"
)

// A token from a page's checks was trusted for a day, so a user who lost
// access to a team kept its values in sidebar refreshes that long. It is
// trusted for an hour, and an expired one fills nothing.
func TestNavRouteValuesAreTrustedForAnHour(t *testing.T) {
	previous := apptest.Config()
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	apptest.SetConfig(cfg)
	t.Cleanup(func() { apptest.SetConfig(previous) })

	if navRouteLifetime > time.Hour {
		t.Errorf("route values are trusted for %v", navRouteLifetime)
	}

	a := &Panel{path: "/admin"}
	sign := func(expires time.Time) string {
		data, _ := json.Marshal(navRouteClaims{Panel: "/admin", Values: map[string]string{"team": "5"}, Expires: expires.Unix()})
		signature, ok := signNavRoute(config.From(nil), data)
		if !ok {
			t.Fatal("no signing key")
		}
		return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature)
	}
	refresh := func(token string) string {
		request := httptest.NewRequest(http.MethodGet, "/admin"+routes.NavRoute, nil)
		request.Header.Set(routes.NavRouteHeader, token)
		return a.withNavRoute(request).PathValue("team")
	}

	if got := refresh(sign(time.Now().Add(time.Minute))); got != "5" {
		t.Fatalf("a current token filled team %q, want 5", got)
	}
	if got := refresh(sign(time.Now().Add(-time.Minute))); got != "" {
		t.Errorf("an expired token filled team %q", got)
	}
}
