package iridium

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/network/middleware"
)

// settledUser reads French and wants their toasts at the bottom left.
type settledUser struct{}

func (settledUser) GetID() string     { return "4" }
func (settledUser) GetLocale() string { return "fr" }
func (settledUser) GetNotificationPosition() notification.NotificationPosition {
	return notification.BottomLeft
}

// settledGuard signs every request in as settledUser, counting the times it
// is asked.
type settledGuard struct{ asked atomic.Int32 }

func (g *settledGuard) User(*http.Request) (user.IUser, error) {
	g.asked.Add(1)
	return settledUser{}, nil
}

func (*settledGuard) LoginURL(_ *http.Request, panelPath, _ string) string { return panelPath }

func (*settledGuard) Logout(_ http.ResponseWriter, _ *http.Request, panelPath string) (string, error) {
	return panelPath, nil
}

// A signed-in user's locale and toast position reached their pages only when
// the app put the user on the request before the panel's middleware. Signed
// in by the panel's auth middleware, as apps sign users in, they got the
// app's defaults: Lang and the page shell (Spa) run before it. Both ask the
// app's guard, which is asked once for the page.
func TestThePageShellUsesTheSignedInUsersSettings(t *testing.T) {
	mux := http.NewServeMux()
	cfg := keyedConfig()
	cfg.AppEnv = config.EnvTest
	g := &settledGuard{}
	cfg.Guard = g
	app := newTestApp(t, cfg).RegisterPanels(panel.New(mux).ID("admin").Path("admin").
		PanelItems(resource.New[struct{}]("Docs").Pages(pages.NewCustomPanelPage("Guide", "/guide"))).
		Middleware(middleware.CSRF).
		PanelMiddleware(middleware.Lang, middleware.Spa).
		AuthMiddleware(middleware.RequireUserAccount)).
		Initialize(mux)
	t.Cleanup(app.Broker().Close)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/docs/guide", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("the page answered %d", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, `<html lang="fr"`) {
		t.Error("the page isn't in the user's locale")
	}
	if !strings.Contains(body, `data-default-position="bottom-left"`) {
		t.Error("the toast container doesn't carry the user's position")
	}
	if asked := g.asked.Load(); asked != 1 {
		t.Errorf("the guard was asked %d times for the page, want once", asked)
	}
}
