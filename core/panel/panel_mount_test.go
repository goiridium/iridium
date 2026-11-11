package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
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

// A panel at the site root (Path("") or Path("/")) mounted "//{path...}" and
// answered every route but "/" with a redirect to itself. A panel needs a path
// of its own, so Path refuses the root.
func TestPanelPathRefusesTheSiteRoot(t *testing.T) {
	for name, path := range map[string]string{"empty": "", "slash": "/", "slashes": "//"} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("Path(%q) mounted a panel at the site root", path)
				}
			}()
			NewPanel(http.NewServeMux()).Path(path)
		})
	}
	if got := NewPanel(http.NewServeMux()).Path("admin").path; got != "/admin" {
		t.Fatalf(`Path("admin") = %q, want "/admin"`, got)
	}
}
