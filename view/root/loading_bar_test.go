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

// HideLoadingBar reaches the browser as an attribute on <html>, which the
// loading bar reads before it adds itself to the page.
func TestHideLoadingBarMarksThePage(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	viewdefaults.RegisterDefaultViews()

	for _, hide := range []bool{false, true} {
		apptest.SetConfig(config.New())
		apptest.Config().HideLoadingBar = hide

		var out bytes.Buffer
		if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		got, ok := doc.Find("html").Attr("data-iridium-loading-bar")
		if hide && got != "off" {
			t.Errorf("hidden: data-iridium-loading-bar = %q, want off", got)
		}
		if !hide && ok {
			t.Errorf("shown: the page has data-iridium-loading-bar=%q", got)
		}
	}
}
