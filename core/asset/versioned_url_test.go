package asset

import (
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
)

var versionedScript = regexp.MustCompile(`^/static/registered/widgets/timeline\.js\?v=[0-9a-f]{12}$`)

// A registered asset used to be served at the same URL whatever its content,
// with an hour of max-age in production, so after an app was updated in place
// browsers kept running the previous build's script for up to an hour. Its URL
// now carries a version from its content, so new content gets a new URL.
func TestAChangedAssetGetsANewURL(t *testing.T) {
	urlFor := func(content string) string {
		withCleanRegistry(t)
		Register(JS("timeline", fstest.MapFS{"timeline.js": &fstest.MapFile{Data: []byte(content)}}, "timeline.js").Package("widgets"))
		return ScriptSrc("timeline", "widgets")
	}

	first := urlFor("export const build = 1;")
	if !versionedScript.MatchString(first) {
		t.Fatalf("ScriptSrc = %q; want the served path with a 12-digit ?v= version", first)
	}
	if same := urlFor("export const build = 1;"); same != first {
		t.Fatalf("the same content gave %q and %q; want one URL", first, same)
	}
	if changed := urlFor("export const build = 2;"); changed == first {
		t.Fatalf("changed content kept the URL %q", first)
	}
}

// Apps find files beside a registered script with path.Dir(ScriptSrc(...)),
// and a module script resolves its own imports and stylesheets against
// import.meta.url. The version is a query, so both still see the package
// folder.
func TestVersionedURLKeepsThePackageFolder(t *testing.T) {
	withCleanRegistry(t)
	Register(JS("timeline", fstest.MapFS{"timeline.js": &fstest.MapFile{Data: []byte("x")}}, "timeline.js").Package("widgets").Module())

	src := ScriptSrc("timeline", "widgets")
	if dir := path.Dir(src); dir != "/static/registered/widgets" {
		t.Fatalf("path.Dir(%q) = %q; want the package folder", src, dir)
	}
	if head := HeadTags(""); !strings.Contains(head, `<script src="`+src+`" type="module">`) {
		t.Fatalf("head does not load the versioned URL %q: %s", src, head)
	}
}

func TestVersionedRequestsAreImmutable(t *testing.T) {
	withCleanRegistry(t)
	previous := apptest.Config().AppEnv
	apptest.Config().AppEnv = config.EnvProduction
	t.Cleanup(func() { apptest.Config().AppEnv = previous })

	files := fstest.MapFS{"app.css": &fstest.MapFile{Data: []byte("body{}")}}
	Register(CSS("app", changingFS{files: &files}, "app.css"))
	href := StyleHref("app")
	bare, _, _ := strings.Cut(href, "?")

	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		serveAsset(rec, httptest.NewRequest(http.MethodGet, url, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", url, rec.Code)
		}
		return rec
	}

	if got := get(href).Header().Get("Cache-Control"); got != immutableCaching {
		t.Errorf("versioned URL: Cache-Control %q; want %q", got, immutableCaching)
	}
	if got := get(bare).Header().Get("Cache-Control"); got != "public, max-age=3600" {
		t.Errorf("unversioned path: Cache-Control %q; want the hour it always had", got)
	}
	if got := get(bare + "?v=000000000000").Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("wrong version: Cache-Control %q; want no-cache", got)
	}

	// A file system that changes under a running app: the version handed
	// out at registration no longer names this content, so it must not be
	// kept under that URL for a year.
	files["app.css"] = &fstest.MapFile{Data: []byte("body{color:red}")}
	stale := get(href)
	if got := stale.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("content changed after registration: Cache-Control %q; want no-cache", got)
	}
	if stale.Body.String() != "body{color:red}" {
		t.Errorf("body %q; want the current content", stale.Body.String())
	}
}

// URL assets are linked as given; an unreadable file is still served at its
// plain path rather than with an empty version.
func TestAssetsWithoutContentKeepTheirURL(t *testing.T) {
	withCleanRegistry(t)
	Register(
		JSURL("cdn", "https://cdn.example.com/lib.js"),
		CSS("missing", fstest.MapFS{}, "missing.css"),
	)
	if got := ScriptSrc("cdn"); got != "https://cdn.example.com/lib.js" {
		t.Errorf("URL asset: %q", got)
	}
	if got := StyleHref("missing"); got != "/static/registered/app/missing.css" {
		t.Errorf("unreadable file: %q", got)
	}
}
