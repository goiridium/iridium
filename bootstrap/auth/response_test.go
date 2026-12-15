package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A denial answers with its status, 403 unless it says otherwise, and tells
// the user its message, or the status's own.
func TestResponseRefusesWithItsStatusAndMessage(t *testing.T) {
	cases := []struct {
		name     string
		response Response
		status   int
		body     string
		hides    bool
	}{
		{"deny", Deny(""), http.StatusForbidden, "Access denied", false},
		{"deny with a message", Deny("Verify your email first"), http.StatusForbidden, "Verify your email first", false},
		{"as not found", DenyAsNotFound(), http.StatusNotFound, "Page not found", true},
		{"as not found, with a message", DenyAsNotFound("No such order"), http.StatusNotFound, "No such order", true},
		{"with a status", DenyWithStatus(http.StatusPaymentRequired, "Upgrade your plan"), http.StatusPaymentRequired, "Upgrade your plan", false},
		{"with a status that isn't a client error", DenyWithStatus(http.StatusInternalServerError), http.StatusForbidden, "Access denied", false},
		{"if false", AllowIf(false), http.StatusForbidden, "Access denied", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			c.response.Refuse(response, httptest.NewRequest(http.MethodGet, "/", nil))
			if response.Code != c.status || strings.TrimSpace(response.Body.String()) != c.body {
				t.Fatalf("refused with %d %q, want %d %q", response.Code, response.Body.String(), c.status, c.body)
			}
			if c.response.HTTPStatus() != c.status || c.response.Hides() != c.hides {
				t.Fatalf("HTTPStatus %d, Hides %v; want %d, %v", c.response.HTTPStatus(), c.response.Hides(), c.status, c.hides)
			}
		})
	}

	allowed := httptest.NewRecorder()
	AllowIf(true).Refuse(allowed, httptest.NewRequest(http.MethodGet, "/", nil))
	if allowed.Code != http.StatusOK || allowed.Body.Len() != 0 || AllowIf(true).Hides() {
		t.Fatalf("an allowed response wrote %d %q", allowed.Code, allowed.Body.String())
	}
	if kept := DenyAsNotFound().WithMessage("Gone").WithCode("gone"); kept.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("WithMessage and WithCode lost the status: %#v", kept)
	}
}
