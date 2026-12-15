package iridium

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/internal/testauth"
)

type officeUser struct{ id string }

func (u officeUser) GetID() string { return u.id }

// The cookie store was one package-level variable, which the app initialized
// last replaced: the first app's sessions no longer opened, and a session
// from one app signed its user in to the other. Each app's cookies are signed
// and encrypted with its own keys.
func TestEachAppOpensOnlyItsOwnSessions(t *testing.T) {
	member := officeUser{id: "7"}
	build := func(keys byte) *IridiumApp {
		cfg := config.New()
		cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{keys}, 32))
		cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{keys + 1}, 32))
		cfg.Guard = sessionguard.New(testauth.Users{member})
		return newTestApp(t, cfg).Initialize(http.NewServeMux())
	}
	north, south := build(0x31), build(0x51)

	apps := map[string]*IridiumApp{"north": north, "south": south}
	for from, issuer := range apps {
		cookie := signIn(t, issuer, member)
		for to, app := range apps {
			want := ""
			if to == from {
				want = member.id
			}
			if got := whoIs(app, cookie); got != want {
				t.Errorf("%s's session at %s signs in %q, want %q", from, to, got, want)
			}
		}
	}
}

// signIn signs u in to app, whose guard is a sessionguard, and returns the
// session cookie it wrote.
func signIn(t *testing.T, app *IridiumApp, u officeUser) *http.Cookie {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(app.Context(r.Context()))
	w := httptest.NewRecorder()
	if err := app.Config.Guard.(*sessionguard.Guard).SignIn(w, r, u); err != nil {
		t.Fatal(err)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == app.Config.SessionCookieName() {
			return c
		}
	}
	t.Fatal("signing in wrote no session cookie")
	return nil
}

// whoIs returns the ID of the user app signs in with cookie, or "".
func whoIs(app *IridiumApp, cookie *http.Cookie) string {
	handler := app.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := ctxbase.NewContext(r, w)
		if u, ok := ctx.User(); ok {
			fmt.Fprint(w, u.GetID())
		}
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Body.String()
}
