package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func TestRefreshSession(t *testing.T) {
	previousConfig, previousStore := config.Config, auth.Store
	t.Cleanup(func() { config.Config, auth.Store = previousConfig, previousStore })
	config.Config = config.NewIridiumConfig()
	config.Config.SessionMaxAge = time.Hour
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"), []byte("fedcba9876543210fedcba9876543210"))

	now := time.Unix(1_000_000, 0)
	cases := map[string]struct {
		opts      RefreshOptions
		age       time.Duration // time since sign-in
		left      time.Duration // time until expires_at
		noCreated bool
		want      time.Duration // new time until expiry; 0 = unchanged
	}{
		"fresh session is left alone":     {age: 10 * time.Minute, left: 50 * time.Minute},
		"half left renews a full window":  {age: 30 * time.Minute, left: 30 * time.Minute, want: time.Hour},
		"expired is never revived":        {age: 2 * time.Hour, left: -time.Minute},
		"default cap is 24 hours":         {age: 23*time.Hour + 50*time.Minute, left: 10 * time.Minute},
		"clamped to the cap":              {age: 23*time.Hour + 40*time.Minute, left: 5 * time.Minute, want: 20 * time.Minute},
		"past the cap does not renew":     {age: 24 * time.Hour, left: 0 * time.Minute},
		"custom cap":                      {opts: RefreshOptions{AbsoluteMax: 2 * time.Hour}, age: 100 * time.Minute, left: 10 * time.Minute, want: 20 * time.Minute},
		"no cap refreshes forever":        {opts: RefreshOptions{AbsoluteMax: NoAbsoluteMax}, age: 500 * time.Hour, left: time.Minute, want: time.Hour},
		"custom window":                   {opts: RefreshOptions{Window: 4 * time.Hour, AbsoluteMax: NoAbsoluteMax}, age: time.Hour, left: time.Hour, want: 4 * time.Hour},
		"unknown sign-in time with a cap": {age: time.Hour, left: time.Minute, noCreated: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			session := sessions.NewSession(auth.Store, ctxkeys.AuthSessionID)
			if !tc.noCreated {
				session.Values["created_at"] = now.Add(-tc.age).Unix()
			}
			expires := now.Add(tc.left).Unix()
			session.Values["expires_at"] = expires
			rec := httptest.NewRecorder()

			refreshSession(rec, httptest.NewRequest(http.MethodGet, "/admin", nil), session, tc.opts, now)

			wrote := len(rec.Result().Cookies()) > 0
			if wrote != (tc.want != 0) {
				t.Fatalf("Set-Cookie written = %v, want %v", wrote, tc.want != 0)
			}
			if tc.want != 0 {
				expires = now.Add(tc.want).Unix()
			}
			if got := session.Values["expires_at"].(int64); got != expires {
				t.Fatalf("expires_at = %d, want %d", got, expires)
			}
		})
	}
}
