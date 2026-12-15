package root_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/view/root"
)

// htmx reads the first htmx-config meta in the page, so a meta tag added to
// the head before any of Iridium's (RootTags, a head hook) could change where
// htmx sends requests. Iridium's own comes first.
func TestTheShellsHtmxConfigComesFirst(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	apptest.Config().RootTags = []string{`<meta name="htmx-config" content='{"mode":"all"}'>`}
	viewdefaults.RegisterDefaultViews()

	var out bytes.Buffer
	if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	metas := doc.Find(`meta[name="htmx-config"]`)
	if metas.Length() < 1 {
		t.Fatalf("no htmx-config meta: %s", out.String())
	}
	if got, _ := metas.First().Attr("content"); got != `{"mode":"same-origin"}` {
		t.Errorf("the first htmx-config meta is %q, want Iridium's", got)
	}
}
