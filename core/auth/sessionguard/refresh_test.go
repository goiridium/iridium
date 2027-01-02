package sessionguard

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

func TestRefresh(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())

	const noMax = time.Duration(-1)
	now := time.Unix(1_000_000, 0)
	cases := map[string]struct {
		window    time.Duration // zero: an hour
		max       time.Duration // zero: 24 hours
		age       time.Duration // time since sign-in
		left      time.Duration // time until expires_at
		noCreated bool
		want      time.Duration // new time until expiry; 0 = unchanged
	}{
		"fresh session is left alone":     {age: 10 * time.Minute, left: 50 * time.Minute},
		"half left renews a full window":  {age: 30 * time.Minute, left: 30 * time.Minute, want: time.Hour},
		"expired is never revived":        {age: 2 * time.Hour, left: -time.Minute},
		"a day's cap":                     {age: 23*time.Hour + 50*time.Minute, left: 10 * time.Minute},
		"clamped to the cap":              {age: 23*time.Hour + 40*time.Minute, left: 5 * time.Minute, want: 20 * time.Minute},
		"past the cap does not renew":     {age: 24 * time.Hour, left: 0 * time.Minute},
		"custom cap":                      {max: 2 * time.Hour, age: 100 * time.Minute, left: 10 * time.Minute, want: 20 * time.Minute},
		"no cap refreshes forever":        {max: noMax, age: 500 * time.Hour, left: time.Minute, want: time.Hour},
		"custom window":                   {window: 4 * time.Hour, max: noMax, age: time.Hour, left: time.Hour, want: 4 * time.Hour},
		"unknown sign-in time with a cap": {age: time.Hour, left: time.Minute, noCreated: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			window, max := tc.window, tc.max
			if window == 0 {
				window = time.Hour
			}
			if max == 0 {
				max = 24 * time.Hour
			}
			session := sessions.NewSession(apptest.Config().CookieStore(), apptest.Config().SessionCookieName())
			if !tc.noCreated {
				session.Values[createdAtKey] = now.Add(-tc.age).Unix()
			}
			expires := now.Add(tc.left).Unix()
			session.Values[expiresAtKey] = expires
			rec := httptest.NewRecorder()

			refresh(rec, httptest.NewRequest(http.MethodGet, "/admin", nil), session, window, max, now)

			wrote := len(rec.Result().Cookies()) > 0
			if wrote != (tc.want != 0) {
				t.Fatalf("Set-Cookie written = %v, want %v", wrote, tc.want != 0)
			}
			if tc.want != 0 {
				expires = now.Add(tc.want).Unix()
			}
			if got := session.Values[expiresAtKey].(int64); got != expires {
				t.Fatalf("expires_at = %d, want %d", got, expires)
			}
		})
	}
}

// A signed-in user's session rolls forward by default once half of it has
// passed, and stays as issued with NoRefresh.
func TestGuardRefreshesActiveSessionsByDefault(t *testing.T) {
	account := &loginTestUser{id: "7", identifier: "ada@example.com"}
	g := useLoginUser(t, account, "test")

	in := httptest.NewRecorder()
	if err := g.SignIn(in, httptest.NewRequest(http.MethodGet, "/admin", nil), account); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	for _, c := range in.Result().Cookies() {
		request.AddCookie(c)
	}
	refreshedAt := func(at time.Duration) bool {
		g.now = func() time.Time { return time.Now().Add(at) }
		out := httptest.NewRecorder()
		g.Refresh(out, request)
		return len(out.Result().Cookies()) > 0
	}

	// SessionMaxAge's 8 hours: nothing to renew an hour in, renewed five in.
	if refreshedAt(time.Hour) {
		t.Error("a session an hour old was renewed; want it left alone until half has passed")
	}
	if !refreshedAt(5 * time.Hour) {
		t.Error("a session five hours into eight was not renewed")
	}

	g.NoRefresh()
	if refreshedAt(5 * time.Hour) {
		t.Error("NoRefresh: the session was renewed")
	}
}

// A window longer than the cookie store keeps a cookie was renewed at its own
// halfway point, after the store had refused the cookie: someone who came
// every day was signed out on day 30.
func TestALongWindowIsRenewedBeforeItsCookieEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		account := &loginTestUser{id: "7", identifier: "ada@example.com"}
		g := useApp(t, accounts(account), "test").RefreshWindow(90 * 24 * time.Hour).MaxLifetime(NoLifetimeLimit)
		out := httptest.NewRecorder()
		if err := g.SignIn(out, httptest.NewRequest(http.MethodGet, "/admin", nil), account); err != nil {
			t.Fatal(err)
		}
		cookie := out.Result().Cookies()[0]
		visit := func() bool {
			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			request.AddCookie(cookie)
			if u, err := g.User(request); err != nil || u == nil {
				return false
			}
			out := httptest.NewRecorder()
			g.Refresh(out, request)
			if renewed := out.Result().Cookies(); len(renewed) > 0 {
				cookie = renewed[0]
			}
			return true
		}

		// SessionMaxAge's 8 hours first, then the window.
		time.Sleep(5 * time.Hour)
		for day := range 100 {
			if !visit() {
				t.Fatalf("signed out on day %d, after coming every day", day)
			}
			time.Sleep(24 * time.Hour)
		}
	})
}
