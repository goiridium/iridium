package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
)

func TestCSRFMiddlewareUsesRequestCookieSecurity(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	config.Config = cfg
	auth.Store = sessions.NewCookieStore([]byte("csrf-test-auth-key-012345678901234567890123"))

	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
