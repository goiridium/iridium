package ctxbase

import (
	stdcontext "context"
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

// Signing in replaces the browser's anonymous ID, and signing out must too.
// The ID is where an anonymous visitor's toasts go: kept, the next person on
// a shared browser would get the ID the previous user could read from their
// own cookies, and that user could open a stream with it and receive the
// next person's toasts.
func TestLogoutReplacesTheAnonymousID(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvTest
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	testauth.Use(t)

	request := httptest.NewRequest(http.MethodPost, "/panel/menu/logout/callback", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	seed := httptest.NewRecorder()
	session, _ := auth.Store.New(request, apptest.Config().SessionCookieName())
	session.Values["user_id"] = "42"
	if err := session.Save(request, seed); err != nil {
		t.Fatal(err)
	}
	request.AddCookie(seed.Result().Cookies()[0])
	request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "anonymous-id-before-sign-out"})

	recorder := httptest.NewRecorder()
	ctx := NewContext(request, recorder)
	if err := ctx.LogoutUser(); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == apptest.Config().AnonCookieName() && cookie.MaxAge < 0 {
			return
		}
	}
	t.Fatal("signing out kept the browser's anonymous ID")
}
