package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func TestPanelRootMountPreservesPanelPrefix(t *testing.T) {
	baseMux := http.NewServeMux()
	panel := NewPanel(baseMux).Path("admin")
	stack := panel.generateStack()
	stack.Root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Fatalf("mounted path = %q, want /", r.URL.Path)
		}
		if panelPath := r.Context().Value(ctxkeys.PanelPath); panelPath != "/admin" {
			t.Fatalf("panel path = %v, want /admin", panelPath)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	response := httptest.NewRecorder()
	baseMux.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; location = %q", response.Code, http.StatusNoContent, response.Header().Get("Location"))
	}
}
