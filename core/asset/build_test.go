package asset

import (
	"regexp"
	"testing"
	"testing/fstest"
)

// buildWith is the build's id with assets, in that order, registered.
func buildWith(t *testing.T, assets ...*Asset) string {
	t.Helper()
	withCleanRegistry(t)
	Register(assets...)
	return BuildID()
}

func script(id, content string) *Asset {
	return JS(id, fstest.MapFS{"app.js": &fstest.MapFile{Data: []byte(content)}}, "app.js")
}

func TestEveryStartOfABuildHasTheSameID(t *testing.T) {
	first := buildWith(t, script("one", "1"), script("two", "2"), JSURL("chat", "https://cdn.example/chat@1.js"))
	if !regexp.MustCompile(`^[0-9a-f]{12}$`).MatchString(first) {
		t.Fatalf("BuildID() = %q; want 12 hex digits", first)
	}
	if again := buildWith(t, JSURL("chat", "https://cdn.example/chat@1.js"), script("two", "2"), script("one", "1")); again != first {
		t.Fatalf("the same assets in another order gave %q and %q; want one id", first, again)
	}
}

func TestAChangedAssetMakesAnotherBuild(t *testing.T) {
	builds := map[string]string{}
	for name, assets := range map[string][]*Asset{
		"no assets":                 {},
		"a script":                  {script("app", "1")},
		"its content changed":       {script("app", "2")},
		"a second script":           {script("app", "1"), script("more", "1")},
		"an external one":           {script("app", "1"), JSURL("chat", "https://cdn.example/chat@1.js")},
		"its next version":          {script("app", "1"), JSURL("chat", "https://cdn.example/chat@2.js")},
		"one the server can't read": {JS("app", fstest.MapFS{}, "app.js")},
	} {
		id := buildWith(t, assets...)
		if other, taken := builds[id]; taken {
			t.Errorf("%q and %q have the same id %q", name, other, id)
		}
		builds[id] = name
	}
}

// An asset registered after a page has asked for the id still counts.
func TestALaterAssetChangesTheID(t *testing.T) {
	before := buildWith(t)
	Register(script("late", "1"))
	if after := BuildID(); after == before {
		t.Fatalf("BuildID() is still %q with an asset registered since", after)
	}
}
