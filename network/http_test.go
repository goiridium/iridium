package network

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
)

func serveStatic(t *testing.T, path string, acceptEncoding string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	GeneralRoutes(mux)
	request := httptest.NewRequest(http.MethodGet, path, nil)
	if acceptEncoding != "" {
		request.Header.Set("Accept-Encoding", acceptEncoding)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// go:embed leaves out files whose names start with "_" or ".", and Vite names
// a shared chunk _commonjsHelpers-<hash>.js, which the date picker's locale
// chunks import: it answered 404 and every locale fell back to English.
func TestEveryBuiltAssetIsServedFromTheEmbeddedFiles(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv = "development"

	root := filepath.Join("..", "static", "assets")
	served := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		url := "/static/assets/" + filepath.ToSlash(relative)
		if response := serveStatic(t, url, ""); response.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", url, response.Code)
		}
		served++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if served == 0 {
		t.Fatal("expected built assets under static/assets")
	}
}

// In production one URL is answered brotli, gzip or plain depending on
// Accept-Encoding; without Vary a shared cache hands brotli to a client that
// cannot read it. And the asset directories are not browsable.
func TestStaticAssetsVaryOnEncodingAndListNoDirectories(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv = "production"

	for _, encoding := range []string{"br", "gzip", ""} {
		response := serveStatic(t, "/static/assets/css/iridium.css", encoding)
		if response.Code != http.StatusOK || !strings.Contains(strings.Join(response.Header().Values("Vary"), ","), "Accept-Encoding") {
			t.Errorf("Accept-Encoding %q: status %d, Vary %v; want 200 with Vary: Accept-Encoding", encoding, response.Code, response.Header().Values("Vary"))
		}
	}
	for _, path := range []string{"/static/assets/js/", "/static/assets/", "/static/assets/css"} {
		if response := serveStatic(t, path, ""); response.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404 (no directory listing); body %.80q", path, response.Code, response.Body.String())
		}
	}
}
