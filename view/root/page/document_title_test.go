package page

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	corepage "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/view/root"
)

// Every page's <title> was the app name, before and after HTMX navigation.
// A full page load records the page's title for the shell's <title>; an HTMX
// navigation (no shell) carries its own <title>, which htmx applies.
func TestAPageNamesItselfInTheDocumentTitle(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	config.Config.AppName = "Iridium E2E"

	page := NewPanelPage(&panel.PanelPageInstance{
		PanelPageConcrete: &panel.PanelPageConcrete{TitleStr: "Cities"},
		BasePageInstance:  &corepage.BasePageInstance{ContentObj: templ.NopComponent},
	})
	render := func(ctx context.Context) string {
		var out bytes.Buffer
		if err := page.Component().Render(ctx, &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		return out.String()
	}

	if html := render(context.Background()); !strings.Contains(html, "<title>Cities | Iridium E2E</title>") {
		t.Errorf("an HTMX navigation carries no page title: %s", html)
	}

	ctx := root.WithDocumentTitle(context.Background())
	if html := render(ctx); strings.Contains(html, "<title>") {
		t.Errorf("a page inside the shell rendered its own <title>: %s", html)
	}
	if got := root.DocumentTitle(root.PageTitle(ctx), config.Config.AppName); got != "Cities | Iridium E2E" {
		t.Errorf("the shell's title is %q", got)
	}
	if got := root.DocumentTitle("", "Iridium E2E"); got != "Iridium E2E" {
		t.Errorf("a page without a title: %q", got)
	}
}
