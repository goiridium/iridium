package root_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/asset"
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
