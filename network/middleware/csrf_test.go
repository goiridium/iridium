package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestCSRFMiddlewareUsesRequestCookieSecurity(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
	})

	cfg := config.New()
	cfg.AppEnv = config.EnvDevelopment
	apptest.SetConfig(cfg)
	apptest.Keyed(apptest.Config())

	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	getRequest := httptest.NewRequest(http.MethodGet, "http://localhost/test", nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, getRequest)

	if getResponse.Code != http.StatusNoContent {
		t.Fatalf("GET status = %d, want %d", getResponse.Code, http.StatusNoContent)
	}
	csrfCookie := findCookie(getResponse.Result().Cookies(), "ir-csrf")
	if csrfCookie == nil {
		t.Fatalf("expected CSRF cookie, got %v", getResponse.Result().Cookies())
	}
	if csrfCookie.Secure {
		t.Fatal("development loopback CSRF cookie must not require HTTPS")
	}
	if csrfCookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("CSRF SameSite = %v, want Strict", csrfCookie.SameSite)
	}

	postRequest := httptest.NewRequest(http.MethodPost, "http://localhost/test", nil)
	postRequest.AddCookie(csrfCookie)
	postRequest.Header.Set("X-CSRF-Token", getResponse.Header().Get("X-CSRF-Token"))
	postResponse := httptest.NewRecorder()
	handler.ServeHTTP(postResponse, postRequest)
	if postResponse.Code != http.StatusNoContent {
		t.Fatalf("POST status = %d, want %d", postResponse.Code, http.StatusNoContent)
	}
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

// A page can have several requests in flight at once (a live form update and a
// table action, say). Each must be accepted with the token the page holds.
func TestCSRFMiddlewareAcceptsConcurrentRequestsWithTheSameToken(t *testing.T) {
	previousConfig := apptest.Config()
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
	})

	apptest.SetConfig(config.New())
	apptest.Keyed(apptest.Config())

	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, httptest.NewRequest(http.MethodGet, "http://localhost/test", nil))
	csrfCookie := findCookie(getResponse.Result().Cookies(), "ir-csrf")
	token := getResponse.Header().Get("X-CSRF-Token")
	if csrfCookie == nil || token == "" {
		t.Fatal("expected the GET to issue a CSRF cookie and token")
	}

	for attempt := 1; attempt <= 2; attempt++ {
		post := httptest.NewRequest(http.MethodPost, "http://localhost/test", nil)
		post.AddCookie(csrfCookie)
		post.Header.Set("X-CSRF-Token", token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, post)
		if response.Code != http.StatusNoContent {
			t.Fatalf("POST %d status = %d, want %d", attempt, response.Code, http.StatusNoContent)
		}
		if got := response.Header().Get("X-CSRF-Token"); got != token {
			t.Fatalf("POST %d advertised token %q, want the session token %q", attempt, got, token)
		}
	}

	forged := httptest.NewRequest(http.MethodPost, "http://localhost/test", nil)
	forged.AddCookie(csrfCookie)
	forged.Header.Set("X-CSRF-Token", "not-the-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, forged)
	if response.Code != http.StatusForbidden {
		t.Fatalf("forged POST status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

// The CSRF cookie ended 30 days after it was written, however much the browser
// was used. A page still open then held a token that no longer worked: a form
// half filled in could not be saved, and one the server refreshes stopped.
func TestTheCSRFCookieLastsAsLongAsItsBrowserIsUsed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler, got := csrfApp(t, &outsideGuard{})
		b := newBrowser(t)
		b.send(handler, http.MethodGet)
		token, binding := b.token, got.binding

		written := 0
		for day := 1; day <= 90; day++ {
			time.Sleep(24 * time.Hour)
			b.token = token
			response, _ := b.send(handler, http.MethodPost)
			if response.Code != http.StatusOK || got.binding != binding {
				t.Fatalf("day %d, from a page opened on day 0: status %d, form binding kept: %v", day, response.Code, got.binding == binding)
			}
			if findCookie(response.Result().Cookies(), apptest.Config().CSRFCookieName()) != nil {
				written++
			}
		}
		if written != 6 {
			t.Errorf("the cookie was written %d times in 90 days, want 6: once each half of its 30", written)
		}

		time.Sleep(31 * 24 * time.Hour)
		b.token = token
		if response, _ := b.send(handler, http.MethodPost); response.Code != http.StatusForbidden {
			t.Errorf("after 31 days of nothing: status %d, want %d", response.Code, http.StatusForbidden)
		}
	})
}
