package asset

import (
	"strings"
	"testing"
	"testing/fstest"
)

func withCleanRegistry(t *testing.T) {
	t.Helper()
	reg.mu.Lock()
	previousAssets := reg.assets
	previousByURL := reg.byURL
	previousSeen := reg.seen
	reg.assets = nil
	reg.byURL = map[string]*Asset{}
	reg.seen = nil
	reg.mu.Unlock()
	t.Cleanup(func() {
		reg.mu.Lock()
		reg.assets = previousAssets
		reg.byURL = previousByURL
		reg.seen = previousSeen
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

	got := HeadTags("nonce-value")
	if strings.Count(got, `id="iridium-theme"`) != 1 {
		t.Fatalf("expected one theme link, got %q", got)
	}
	if !strings.Contains(got, `href="/static/registered/app/ocean.css" data-theme="ocean"`) {
		t.Fatalf("expected the marked default theme, got %q", got)
	}
	if !strings.Contains(got, `data-themes="[{&#34;name&#34;:&#34;slate&#34;,&#34;href&#34;:&#34;/static/registered/app/slate.css&#34;},{&#34;name&#34;:&#34;ocean&#34;,&#34;href&#34;:&#34;/static/registered/app/ocean.css&#34;}]"`) {
		t.Fatalf("expected the registered theme allowlist, got %q", got)
	}
	if strings.Count(got, `/static/registered/app/slate.css`) != 1 {
		t.Fatalf("expected the inactive theme only in the allowlist, got %q", got)
	}
	if !strings.Contains(got, `<link rel="stylesheet" href="/static/registered/app/app.css"`) {
		t.Fatalf("expected ordinary stylesheets to remain registered, got %q", got)
	}
}

func TestHeadTagsUsesFirstThemeWhenNoDefaultIsMarked(t *testing.T) {
	withCleanRegistry(t)
	themeFS := fstest.MapFS{
		"first.css":  &fstest.MapFile{Data: []byte(":root{}")},
		"second.css": &fstest.MapFile{Data: []byte(":root{}")},
	}

	Register(
		CSS("first", themeFS, "first.css").Theme("first"),
		CSS("second", themeFS, "second.css").Theme("second"),
	)

	if got := HeadTags(""); !strings.Contains(got, `href="/static/registered/app/first.css" data-theme="first"`) {
		t.Fatalf("expected the first registered theme as the fallback, got %q", got)
	}
}
