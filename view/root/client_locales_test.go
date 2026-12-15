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
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/i18n/translations"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/view/root"
)

// The browser's language switcher keeps only a locale the page lists, so a
// language the app adds must reach the page.
func TestPageListsTheCatalogueLocales(t *testing.T) {
	previousConfig, previousTranslator := apptest.Config(), i18n.GlobalTranslator
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		i18n.SetTranslator(previousTranslator)
	})
	viewdefaults.RegisterDefaultViews()
	apptest.SetConfig(config.New())
	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en": translations.En,
		"it": {"ui.actions.cancel": "Annulla"},
	}))

	var out bytes.Buffer
	if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got, _ := doc.Find("#iridium-translations").Attr("data-locales"); got != "en it" {
		t.Fatalf("data-locales = %q, want %q", got, "en it")
	}
}
