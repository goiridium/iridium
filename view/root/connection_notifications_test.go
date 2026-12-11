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

// HideConnectionNotifications reaches the browser as an attribute on <html>,
// which the live-update stream reads before it shows a connection toast.
func TestHideConnectionNotificationsMarksThePage(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	viewdefaults.RegisterDefaultViews()

	for _, hide := range []bool{false, true} {
		apptest.SetConfig(config.New())
		apptest.Config().HideConnectionNotifications = hide

		var out bytes.Buffer
		if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		got, ok := doc.Find("html").Attr("data-iridium-connection-notifications")
		if hide && got != "off" {
			t.Errorf("hidden: data-iridium-connection-notifications = %q, want off", got)
		}
		if !hide && ok {
			t.Errorf("shown: the page has data-iridium-connection-notifications=%q", got)
		}
	}
}
