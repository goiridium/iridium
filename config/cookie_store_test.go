package config_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/goiridium/iridium/config"
)

func withKeys(appKey, encryptionKey byte) *config.IridiumConfig {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{appKey}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{encryptionKey}, 32))
	return cfg
}

// The cookie store was one package-level variable, whose keys were the last
// app's. A config's store signs and encrypts with its own keys: configs with
// the same keys share one, a config with other keys can't open its cookies,
// and one without keys keeps none.
func TestACookieStoreOpensOnlyItsOwnKeysCookies(t *testing.T) {
	north, northAgain, south := withKeys(1, 2), withKeys(1, 2), withKeys(3, 4)
	if north.CookieStore() != northAgain.CookieStore() {
		t.Error("two configs with the same keys built two stores")
	}

	const name = "session"
	saving := httptest.NewRequest(http.MethodGet, "/", nil)
	saved := httptest.NewRecorder()
	session, _ := north.CookieStore().New(saving, name)
	session.Values["user_id"] = "7"
	if err := session.Save(saving, saved); err != nil {
		t.Fatal(err)
	}
	opened := func(cfg *config.IridiumConfig) any {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		for _, c := range saved.Result().Cookies() {
			r.AddCookie(c)
		}
		session, _ := cfg.CookieStore().Get(r, name)
		return session.Values["user_id"]
	}
	if got := opened(northAgain); got != "7" {
		t.Errorf("a config with the same keys opened %v, want 7", got)
	}
	if got := opened(south); got != nil {
		t.Errorf("a config with other keys opened %v", got)
	}

	bare := config.New()
	unsaved, _ := bare.CookieStore().New(saving, name)
	unsaved.Values["user_id"] = "7"
	if err := unsaved.Save(saving, httptest.NewRecorder()); err == nil {
		t.Error("a config without keys saved a cookie")
	}
}

// The store refused any cookie more than 30 days old, so a longer SessionMaxAge
// signed its users out on day 30.
func TestACookieStoreKeepsACookieAsLongAsASessionLasts(t *testing.T) {
	const day = 24 * time.Hour
	cases := map[string]struct {
		sessionMaxAge, age time.Duration
		kept               bool
	}{
		"sessions of 90 days, on day 89": {90 * day, 89 * day, true},
		"sessions of 90 days, on day 91": {90 * day, 91 * day, false},
		"by default, on day 29":          {0, 29 * day, true},
		"by default, on day 31":          {0, 31 * day, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := withKeys(1, 2)
				cfg.SessionMaxAge = tc.sessionMaxAge
				request := httptest.NewRequest(http.MethodGet, "/", nil)
				saved := httptest.NewRecorder()
				session, _ := cfg.CookieStore().New(request, "session")
				session.Values["user_id"] = "7"
				if err := session.Save(request, saved); err != nil {
					t.Fatal(err)
				}

				time.Sleep(tc.age)
				later := httptest.NewRequest(http.MethodGet, "/", nil)
				later.AddCookie(saved.Result().Cookies()[0])
				opened, _ := cfg.CookieStore().New(later, "session")
				if kept := opened.Values["user_id"] == "7"; kept != tc.kept {
					t.Errorf("the cookie was kept: %v, want %v", kept, tc.kept)
				}
			})
		})
	}
}
