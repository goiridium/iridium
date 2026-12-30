package root_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/view/root"
)

// The browser compares the page's build with the server's
// (static/js/utils/build.js).
func TestAPageNamesItsBuild(t *testing.T) {
	viewdefaults.RegisterDefaultViews()

	var out bytes.Buffer
	if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(&out)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := doc.Find(`head meta[name="iridium-build"]`).AttrOr("content", ""); got != asset.BuildID() {
		t.Fatalf("the page's build is %q, want %q", got, asset.BuildID())
	}
}

// What the app keeps in the browser is named by its cookie prefix
// (static/js/utils/table_state.js).
func TestAPageNamesItsApp(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	viewdefaults.RegisterDefaultViews()

	for prefix, want := range map[string]string{"": "ir-", "portal-": "portal-"} {
		apptest.SetConfig(config.New())
		apptest.Config().CookiePrefix = prefix
		var out bytes.Buffer
		if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(&out)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got := doc.Find(`head meta[name="iridium-app"]`).AttrOr("content", ""); got != want {
			t.Errorf("with the cookie prefix %q the page names its app %q, want %q", prefix, got, want)
		}
	}
}
