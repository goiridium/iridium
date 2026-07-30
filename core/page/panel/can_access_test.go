package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxPanel"
)

func TestCanAccessStopsAfterAllowedHandler(t *testing.T) {
	page := NewCustomPanelPage("Allowed", "/allowed").
		CanAccess(func(*ctxPanel.PanelPage) bool {
			return true
		})
	if len(page.AuthMiddlewareArr) != 1 {
		t.Fatalf("registered %d access middleware, want 1", len(page.AuthMiddlewareArr))
	}

	handler := page.AuthMiddlewareArr[0](http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/allowed", nil))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; location = %q", response.Code, http.StatusNoContent, response.Header().Get("Location"))
	}
}
