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

// The scripts write their hints for developers in the console only on a page
// that says it is one in development.
func TestOnlyDevelopmentMarksThePage(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	viewdefaults.RegisterDefaultViews()

	for env, want := range map[config.Env]bool{
		config.EnvProduction:  false,
		config.EnvDevelopment: true,
	} {
		apptest.SetConfig(config.New())
		apptest.Config().AppEnv = env

		var out bytes.Buffer
		if err := root.Root().Render(templ.WithChildren(context.Background(), templ.NopComponent), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if _, got := doc.Find("html").Attr("data-iridium-development"); got != want {
			t.Errorf("%v: marked %t, want %t", env, got, want)
		}
	}
}
