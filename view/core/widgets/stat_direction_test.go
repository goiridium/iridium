package widgets

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/widget/stats"
)

// A stat's value took the page's direction, so a right-to-left panel showed
// "-12.5%" as "12.5%-".
func TestStatTextKeepsItsOwnDirection(t *testing.T) {
	concrete := &stats.StatsWidgetConcrete{Stats: []stats.StatConcrete{{Title: "Growth", Description: "-12.5%"}}}
	var rendered bytes.Buffer
	if err := NewStatWidgets(concrete).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<p class="ir-stat-widget-title" dir="auto">`,
		`<p class="ir-stat-widget-description" dir="auto"`,
	} {
		if !strings.Contains(rendered.String(), want) {
			t.Errorf("want %s in %s", want, rendered.String())
		}
	}
}
