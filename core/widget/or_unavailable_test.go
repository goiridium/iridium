package widget_test

import (
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/core/widget/stats"
)

// A widget type of an app's own that renders itself has nothing to render when
// a callback of it failed: its resolver gives nil, or a nil pointer in the
// interface.
func TestOrUnavailableStandsInForAWidgetThatFailed(t *testing.T) {
	var failed *stats.StatsWidgetConcrete
	for name, resolved := range map[string]widget.IWidgetConcrete{"nil": nil, "a nil pointer": failed} {
		standIn := widget.OrUnavailable(resolved, "/routes")
		var html strings.Builder
		if err := standIn.Component().Render(t.Context(), &html); err != nil {
			t.Fatal(err)
		}
		if standIn.GetSlug() != "/routes" || !strings.HasPrefix(html.String(), "<p>") {
			t.Errorf("%s gives the widget %q with %q, want the rendering error", name, standIn.GetSlug(), html.String())
		}
	}

	resolved := &stats.StatsWidgetConcrete{}
	if got := widget.OrUnavailable(resolved, "/routes"); got != widget.IWidgetConcrete(resolved) {
		t.Errorf("a widget that resolved was replaced by %T", got)
	}
}
