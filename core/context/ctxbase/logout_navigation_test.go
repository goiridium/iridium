package ctxbase

import (
	stdcontext "context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/gorilla/sessions"
)

func TestLogoutClearsSessionAndReturnsToPanelLogin(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvTest
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	testauth.Use(t)

	for _, panelPath := range []string{"/admin", "/operator", ""} {
		for _, htmx := range []bool{false, true} {
			request := httptest.NewRequest(http.MethodPost, "/panel/menu/logout/callback", nil)
			request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, panelPath))
			request.Header.Set("HX-Current-URL", "https://other.example/private")
			if htmx {
				request.Header.Set("HX-Request", "true")
			}
			seed := httptest.NewRecorder()
			session, _ := auth.Store.New(request, apptest.Config().SessionCookieName())
			session.Values["user_id"] = "42"
			if err := session.Save(request, seed); err != nil {
				t.Fatal(err)
			}
			request.AddCookie(seed.Result().Cookies()[0])
			recorder := httptest.NewRecorder()
			ctx := NewContext(request, recorder)
			if err := ctx.LogoutUser(); err != nil {
				t.Fatal(err)
			}
			location, status := recorder.Header().Get("Location"), http.StatusSeeOther
			if htmx {
				location, status = recorder.Header().Get("HX-Redirect"), http.StatusOK
			}
			if location != panelPath+"/login" || recorder.Code != status {
				t.Errorf("panel %q HTMX %v: status %d destination %q", panelPath, htmx, recorder.Code, location)
			}
			deleted := map[string]bool{}
			for _, cookie := range recorder.Result().Cookies() {
				if cookie.MaxAge < 0 {
					deleted[cookie.Name] = true
				}
			}
			if !deleted[apptest.Config().SessionCookieName()] || !deleted[apptest.Config().CSRFCookieName()] {
				t.Errorf("session and CSRF cookies were not both deleted: %v", deleted)
			}
			var triggers map[string]any
			if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
				t.Fatal(err)
			}
			if _, ok := triggers["ClearHTMXSession"]; !ok {
				t.Error("logout did not clear saved table state")
			}
		}
	}
}
