package asset

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/goiridium/iridium/core/logger"
)

func withCleanRegistry(t *testing.T) {
	t.Helper()
	reg.mu.Lock()
	previousAssets := reg.assets
	previousByURL := reg.byURL
	previousSeen := reg.seen
	previousBuildID := reg.buildID
	reg.assets = nil
	reg.byURL = map[string]*Asset{}
	reg.seen = nil
	reg.buildID = ""
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.assets = previousAssets
		reg.byURL = previousByURL
		reg.seen = previousSeen
		reg.buildID = previousBuildID
		reg.mu.Unlock()
	})
}

func TestHeadTagsUsesDedicatedFaviconRoute(t *testing.T) {
	reg.mu.Lock()
	previous := reg.favicon
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.favicon = previous
		reg.mu.Unlock()
	})

	Favicon(fstest.MapFS{
		"public/icons/app.ico": &fstest.MapFile{Data: []byte("icon")},
	}, "public/icons/app.ico")

	if got := HeadTags(""); got != `<link rel="icon" href="/favicon.ico"/>` {
		t.Fatalf("expected the embedded favicon route in the head, got %q", got)
	}
}

func TestHeadTagsPreservesExternalFaviconURL(t *testing.T) {
	reg.mu.Lock()
	previous := reg.favicon
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.favicon = previous
		reg.mu.Unlock()
	})

	FaviconURL("https://cdn.example.com/app.ico")

	if got := HeadTags(""); got != `<link rel="icon" href="https://cdn.example.com/app.ico"/>` {
		t.Fatalf("expected the external favicon URL in the head, got %q", got)
	}
}

func TestHeadTagsRendersOneClientSwitchableTheme(t *testing.T) {
	withCleanRegistry(t)
	themeFS := fstest.MapFS{
		"themes/slate.css": &fstest.MapFile{Data: []byte(":root{}")},
		"themes/ocean.css": &fstest.MapFile{Data: []byte(":root{}")},
		"app.css":          &fstest.MapFile{Data: []byte("body{}")},
	}

	Register(
		CSS("slate", themeFS, "themes/slate.css").Theme("slate"),
		CSS("ocean", themeFS, "themes/ocean.css").Theme("ocean").DefaultTheme(),
		CSS("app", themeFS, "app.css"),
	)

	themeVersion := fileVersion(themeFS, "themes/ocean.css")
	appVersion := fileVersion(themeFS, "app.css")
	got := HeadTags("nonce-value")
	if strings.Count(got, `id="iridium-theme"`) != 1 {
		t.Fatalf("expected one theme link, got %q", got)
	}
	if !strings.Contains(got, `data-default-href="/static/registered/app/ocean.css?v=`+themeVersion+`" data-theme="ocean"`) {
		t.Fatalf("expected the marked default theme, got %q", got)
	}
	if !strings.Contains(got, `data-themes="[{&#34;name&#34;:&#34;slate&#34;,&#34;href&#34;:&#34;/static/registered/app/slate.css?v=`+themeVersion+`&#34;},{&#34;name&#34;:&#34;ocean&#34;,&#34;href&#34;:&#34;/static/registered/app/ocean.css?v=`+themeVersion+`&#34;}]"`) {
		t.Fatalf("expected the registered theme allowlist, got %q", got)
	}
	if strings.Count(got, `/static/registered/app/slate.css`) != 1 {
		t.Fatalf("expected the inactive theme only in the allowlist, got %q", got)
	}
	if !strings.Contains(got, `<link rel="stylesheet" href="/static/registered/app/app.css?v=`+appVersion+`"`) {
		t.Fatalf("expected ordinary stylesheets to remain registered, got %q", got)
	}
}

// The theme link carried the default theme in its href, so a browser that had
// saved another theme fetched both stylesheets and showed the default until
// the switcher ran. The link has no href; a script right after it, with the
// page's nonce, gives it the saved theme or the default.
func TestHeadTagsLetsTheSavedThemeLoadFirst(t *testing.T) {
	withCleanRegistry(t)
	themeFS := fstest.MapFS{
		"slate.css": &fstest.MapFile{Data: []byte(":root{}")},
		"ocean.css": &fstest.MapFile{Data: []byte(":root{}")},
	}

	Register(
		CSS("slate", themeFS, "slate.css").Theme("slate"),
		CSS("ocean", themeFS, "ocean.css").Theme("ocean").DefaultTheme(),
	)

	got := HeadTags("nonce-value")
	link := got[strings.Index(got, `<link id="iridium-theme"`):]
	link = link[:strings.Index(link, `/>`)]
	if strings.Contains(link, ` href=`) {
		t.Fatalf("expected the theme link to have no href before its script runs, got %q", link)
	}
	if !strings.Contains(link, ` blocking="render"`) {
		t.Fatalf("expected the theme link to hold the first paint until its stylesheet loads, got %q", link)
	}
	if !strings.Contains(got, `/><script nonce="nonce-value">`+themeLinkScript+`</script>`) {
		t.Fatalf("expected the theme script, with the nonce, right after the link, got %q", got)
	}
}

func TestHeadTagsLeavesThemesInactiveWhenNoDefaultIsMarked(t *testing.T) {
	withCleanRegistry(t)
	themeFS := fstest.MapFS{
		"first.css":  &fstest.MapFile{Data: []byte(":root{}")},
		"second.css": &fstest.MapFile{Data: []byte(":root{}")},
	}

	Register(
		CSS("first", themeFS, "first.css").Theme("first"),
		CSS("second", themeFS, "second.css").Theme("second"),
	)

	got := HeadTags("")
	if !strings.Contains(got, `<link id="iridium-theme" rel="stylesheet" blocking="render" data-theme=""`) {
		t.Fatalf("expected an inactive theme link for the built-in theme, got %q", got)
	}
	if strings.Contains(got, `rel="stylesheet" href="/static/registered/app/first.css`) ||
		strings.Contains(got, `rel="stylesheet" href="/static/registered/app/second.css`) {
		t.Fatalf("expected registered themes to remain inactive, got %q", got)
	}
	if !strings.Contains(got, `/static/registered/app/first.css`) ||
		!strings.Contains(got, `/static/registered/app/second.css`) {
		t.Fatalf("expected inactive themes in the client allowlist, got %q", got)
	}
}

func TestThemeRejectsReservedDefaultName(t *testing.T) {
	previous := logger.Asserts()
	logger.SetAsserts(true)
	t.Cleanup(func() {
		logger.SetAsserts(previous)
	})

	panicked := false
	func() {
		defer func() {
			panicked = recover() != nil
		}()
		CSS("custom", fstest.MapFS{}, "custom.css").Theme(builtInThemeName)
	}()

	if !panicked {
		t.Fatalf("expected %q to remain reserved for the built-in theme", builtInThemeName)
	}
}

// CSS variables are rendered inside <style>, a raw-text element where HTML
// entities are not decoded. They used to be HTML-escaped, so quoted values such
// as font stacks or url("...") became literal &#34; and broke the rule. Values
// must reach CSS unchanged, while "<" is still neutralized so a value cannot
// close the <style> element.
func TestCSSVariablesRenderValuesVerbatimAndCannotCloseStyle(t *testing.T) {
	reg.mu.Lock()
	previous := reg.cssVars
	reg.cssVars = map[string]string{}
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.cssVars = previous
		reg.mu.Unlock()
	})

	RegisterCSSVariables(map[string]string{
		"brand-font": `"IBM Plex Sans", sans-serif`,
		"hero":       `url("/static/registered/app/a&b.jpg")`,
		"escape":     `</style><script>alert(1)</script>`,
		"bad name":   "red",
	})
	got := HeadTags("")

	for _, want := range []string{
		`--brand-font:"IBM Plex Sans", sans-serif;`,
		`--hero:url("/static/registered/app/a&b.jpg");`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %s in %s", want, got)
		}
	}
	if strings.Count(strings.ToLower(got), "</style") != 1 {
		t.Errorf("a CSS variable value closed the <style> element: %s", got)
	}
	if strings.Contains(got, "bad name") {
		t.Errorf("an invalid custom property name was rendered: %s", got)
	}
}

// A file asset registered with a directory path used to answer 200 with an
// empty body, hiding the configuration mistake. It is now a 404.
func TestFileAssetRegisteredToDirectoryIsNotFound(t *testing.T) {
	fsys := fstest.MapFS{"public/app.css": &fstest.MapFile{Data: []byte("body{}")}}
	rec := httptest.NewRecorder()
	streamFile(rec, httptest.NewRequest(http.MethodGet, "/public", nil), fsys, "public", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, body %q; want 404", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	streamFile(rec, httptest.NewRequest(http.MethodGet, "/app.css", nil), fsys, "public/app.css", "", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "body{}" {
		t.Fatalf("regular file: status %d, body %q", rec.Code, rec.Body.String())
	}
}
