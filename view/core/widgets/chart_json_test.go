package widgets

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"math"
	"reflect"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/core/widget/chart"
)

// A number that isn't finite has no JSON form, and json.Marshal refused the
// whole series for one NaN: the chart drew none of its series.
func TestAChartDrawsItsSeriesAroundANumberThatIsNotFinite(t *testing.T) {
	concrete := chart.NewChartWidgetConcrete("rates").SetData(map[string]any{
		"categories": []string{"Jan", "Feb", "Mar"},
		"series": []map[string]any{
			{"name": "Conversion", "data": []float64{0.5, math.NaN(), 0.6}},
			{"name": "Growth", "data": []any{1, math.Inf(1), float32(math.Inf(-1))}},
		},
	})
	var rendered bytes.Buffer
	if err := NewChart(concrete).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatal(err)
	}
	attribute := regexp.MustCompile(`data-chart-series="([^"]*)"`).FindStringSubmatch(rendered.String())
	if attribute == nil {
		t.Fatalf("no series in %s", rendered.String())
	}
	var series []map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(attribute[1])), &series); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"name": "Conversion", "data": []any{0.5, nil, 0.6}},
		{"name": "Growth", "data": []any{1.0, nil, nil}},
	}
	if !reflect.DeepEqual(series, want) {
		t.Errorf("series %v, want %v", series, want)
	}
}

// Data with only finite numbers is marshalled as it always was.
func TestChartJSONLeavesFiniteDataAsItWas(t *testing.T) {
	data := map[string]any{"b": []float32{0.1, 2}, "a": []int{1, 2}, "c": []byte("hi")}
	got, err := chartJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(data)
	if string(got) != string(want) {
		t.Errorf("got %s, want %s", got, want)
	}
}
