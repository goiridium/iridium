package widgets

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/widget/chart"
)

func renderChart(t *testing.T, chartType string, data map[string]any) string {
	t.Helper()
	concrete := chart.NewChartWidgetConcrete("sales").SetData(data)
	concrete.Type = chartType
	var rendered bytes.Buffer
	if err := NewChart(concrete).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatal(err)
	}
	return rendered.String()
}

// A chart without values drew bare axes from 0 to 1, which read as a chart
// that hadn't loaded, or as zeros.
func TestAChartWithoutValuesSaysSo(t *testing.T) {
	type series struct {
		Name string    `json:"name"`
		Data []float64 `json:"data,omitempty"`
	}
	months := []string{"Jan", "Feb"}
	for name, given := range map[string]any{
		"no series":           nil,
		"a nil list":          []map[string]any(nil),
		"an empty list":       []map[string]any{},
		"a series of nothing": []map[string]any{{"name": "Online", "data": []int{}}},
		"a series of nil":     []map[string]any{{"name": "Online", "data": nil}},
		"a nil slice":         []map[string]any{{"name": "Online", "data": []float64(nil)}},
		"only nulls":          []map[string]any{{"name": "Online", "data": []any{nil, nil}}, {"name": "In store", "data": []any{nil}}},
		"only NaN":            []map[string]any{{"name": "Rate", "data": []float64{math.NaN(), math.Inf(1)}}},
		"a struct":            []series{{Name: "Online"}},
		"decoded JSON":        json.RawMessage(`[{"name": "Online", "data": [null]}]`),
	} {
		for _, chartType := range []string{"area", "pie"} {
			rendered := renderChart(t, chartType, map[string]any{"categories": months, "series": given, "height": 200})
			if !strings.Contains(rendered, `<p id="chart-sales" class="ir-chart-empty" style="min-height: 200px;">No data to show</p>`) ||
				strings.Contains(rendered, "data-chart-pending") {
				t.Errorf("%s chart, %s: rendered %s", chartType, name, rendered)
			}
		}
	}
}

// Zeros are values, and so is one value among nulls. Data in a shape a chart
// doesn't read is the app's mistake, not a chart without data.
func TestAChartWithAValueIsDrawn(t *testing.T) {
	for name, series := range map[string]any{
		"zeros":             []map[string]any{{"name": "Online", "data": []int{0, 0}}},
		"one value":         []map[string]any{{"name": "Online", "data": []any{nil, nil}}, {"name": "In store", "data": []any{nil, 3}}},
		"numbers as text":   []map[string]any{{"name": "Online", "data": []string{"4"}}},
		"points":            []map[string]any{{"name": "Online", "data": []map[string]any{{"x": 1, "y": 2}}}},
		"a pie's flat list": []int{0, 5},
		"another key":       []map[string]any{{"name": "Online", "values": []int{1}}},
		"a map of values":   []map[string]any{{"name": "Online", "data": map[string]int{"Jan": 1}}},
		"not a list":        map[string]any{"Online": []int{1}},
		"not marshalled":    []map[string]any{{"name": "Online", "data": func() {}}},
	} {
		rendered := renderChart(t, "area", map[string]any{"series": series})
		if strings.Contains(rendered, "ir-chart-empty") || !strings.Contains(rendered, "data-chart-pending") {
			t.Errorf("%s: rendered %s", name, rendered)
		}
	}
}
