package asset

import (
	"testing"
	"testing/fstest"
)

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
