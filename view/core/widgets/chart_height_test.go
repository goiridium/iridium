package widgets

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/widget/chart"
)

// A chart's "height" was read only when it was an int, so 400.0 (a number
// decoded from JSON), int64(400) or "400" fell back to 280.
func TestAChartTakesItsHeightInAnyNumericForm(t *testing.T) {
	for _, height := range []any{400, int64(400), 400.0, float32(400), "400"} {
		concrete := chart.NewChartWidgetConcrete("sales").SetData(map[string]any{
			"height": height,
			"series": []map[string]any{{"name": "Sales", "data": []int{1}}},
		})
		var rendered bytes.Buffer
		if err := NewChart(concrete).Component().Render(context.Background(), &rendered); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(rendered.String(), `data-chart-height="400"`) {
			t.Errorf("height %#v: rendered %s", height, rendered.String())
		}
	}
	if got := chartHeight(-5); got != 280 {
		t.Errorf("a negative height gave %d, want the default 280", got)
	}
}
