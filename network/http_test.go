package network

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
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
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvDevelopment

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

// In production one URL is answered gzip or plain depending on
// Accept-Encoding; without Vary a shared cache hands gzip to a client that
// cannot read it. And the asset directories are not browsable.
func TestStaticAssetsVaryOnEncodingAndListNoDirectories(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().AppEnv = config.EnvProduction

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

// Iridium's own bundle (iridium.js, iridium.css, the chart and date picker
// scripts) is embedded, so it has no modification time, and it was sent with
// no validator: every full page load downloaded all of it again. Each copy
// sent (plain, gzip) now has an ETag from its content, a request
// carrying it gets 304, and no-cache makes the browser check on every load
// since the URLs carry no version.
func TestStaticAssetsCanBeRevalidated(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })

	for _, appEnv := range []string{"production", "development"} {
		apptest.SetConfig(config.New())
		apptest.Config().AppEnv, _ = config.ParseEnv(appEnv)
		tags := map[string]string{}
		for _, encoding := range []string{"", "br", "gzip", "gzip, deflate, br"} {
			first := serveStatic(t, "/static/assets/js/iridium.js", encoding)
			tag := first.Header().Get("ETag")
			if first.Code != http.StatusOK || tag == "" || first.Header().Get("Cache-Control") != "no-cache" {
				t.Fatalf("%s, Accept-Encoding %q: status %d, ETag %q, Cache-Control %q; want 200 with an ETag and no-cache",
					appEnv, encoding, first.Code, tag, first.Header().Get("Cache-Control"))
			}
			tags[encoding] = tag

			mux := http.NewServeMux()
			GeneralRoutes(mux)
			request := httptest.NewRequest(http.MethodGet, "/static/assets/js/iridium.js", nil)
			request.Header.Set("Accept-Encoding", encoding)
			request.Header.Set("If-None-Match", tag)
			again := httptest.NewRecorder()
			mux.ServeHTTP(again, request)
			if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
				t.Fatalf("%s, Accept-Encoding %q: revalidating got %d with %d bytes, want 304 and no body", appEnv, encoding, again.Code, again.Body.Len())
			}
		}
		if appEnv == "production" && tags["gzip"] == tags[""] {
			t.Fatalf("the gzip copy shares the plain copy's ETag: %v", tags)
		}
	}
}

// The bundle no longer carries .gz and .br copies of each file, so in
// production Iridium gzips its embedded JS and CSS itself: a client that
// accepts gzip gets the file compressed, and one that doesn't, or refuses it
// with q=0, or a development server, gets it as it is. On the old code, with
// no .gz files built, every response was plain.
func TestProductionGzipsEmbeddedAssets(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })

	for _, asset := range []struct{ url, file, contentType string }{
		{"/static/assets/js/iridium.js", "js/iridium.js", "text/javascript"},
		{"/static/assets/css/iridium.css", "css/iridium.css", "text/css"},
	} {
		want, err := os.ReadFile(filepath.Join("..", "static", "assets", filepath.FromSlash(asset.file)))
		if err != nil {
			t.Fatal(err)
		}

		apptest.SetConfig(config.New())
		apptest.Config().AppEnv = config.EnvProduction
		response := serveStatic(t, asset.url, "gzip, deflate, br")
		if response.Code != http.StatusOK || response.Header().Get("Content-Encoding") != "gzip" {
			t.Fatalf("%s: status %d, Content-Encoding %q; want 200 gzip", asset.url, response.Code, response.Header().Get("Content-Encoding"))
		}
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, asset.contentType) {
			t.Errorf("%s: Content-Type %q, want %s", asset.url, got, asset.contentType)
		}
		if response.Body.Len() >= len(want) {
			t.Errorf("%s: sent %d bytes for a %d-byte file", asset.url, response.Body.Len(), len(want))
		}
		reader, err := gzip.NewReader(bytes.NewReader(response.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(reader)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: the gzip body doesn't decompress to the file (%d bytes, error %v)", asset.url, len(got), err)
		}

		for _, accept := range []string{"", "br", "gzip;q=0, br", "identity"} {
			if plain := serveStatic(t, asset.url, accept); plain.Header().Get("Content-Encoding") != "" || !bytes.Equal(plain.Body.Bytes(), want) {
				t.Errorf("%s, Accept-Encoding %q: Content-Encoding %q, want the file as it is", asset.url, accept, plain.Header().Get("Content-Encoding"))
			}
		}

		apptest.SetConfig(config.New())
		apptest.Config().AppEnv = config.EnvDevelopment
		if dev := serveStatic(t, asset.url, "gzip"); dev.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s in development: Content-Encoding %q, want the file as it is", asset.url, dev.Header().Get("Content-Encoding"))
		}
	}
}
