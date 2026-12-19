package example

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// The starter dashboard links to the docs and the repository, and asks the
// reader to star the repository, in their language.
func TestTheStarterDashboardAsksForAStar(t *testing.T) {
	for locale, label := range map[string]string{"en": "Star on GitHub", "de": "Auf GitHub einen Stern geben"} {
		ctx := context.WithValue(context.Background(), ctxkeys.Locale, locale)
		var rendered bytes.Buffer
		if err := Dashboard().Render(ctx, &rendered); err != nil {
			t.Fatalf("render dashboard: %v", err)
		}
		button := regexp.MustCompile(`<a href="https://github.com/goiridium/iridium" target="_blank"[^>]*>\s*` + regexp.QuoteMeta(label) + `\s*<div[^>]*><svg`)
		if !button.Match(rendered.Bytes()) {
			t.Errorf("%s: no %q button to the repository, with its icon:\n%s", locale, label, rendered.String())
		}
	}
}
