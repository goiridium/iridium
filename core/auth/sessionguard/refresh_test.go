package sessionguard

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

func TestRefresh(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	apptest.SetConfig(config.New())
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))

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
			session := sessions.NewSession(auth.Store, apptest.Config().SessionCookieName())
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
