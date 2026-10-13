package chart

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

// nilCtx is a zero-value context sufficient for testing static values.
var nilCtx = (*ctxWidget.Widget)(nil)

// -----------------------------------------------------------------------
// ChartWidgetResolvable - ChartData
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_ChartData_Static(t *testing.T) {
	data := map[string]any{"series": []int{1, 2, 3}}
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").ChartData(data)
	got := w.Data.Get(nilCtx)
	if len(got) != len(data) {
		t.Errorf("expected data length %d, got %d", len(data), len(got))
	}
	if _, ok := got["series"]; !ok {
		t.Error("expected 'series' key in resolved data")
	}
}

func TestChartWidgetResolvable_ChartDataFn(t *testing.T) {
	called := false
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").ChartDataFn(func(_ *ctxWidget.Widget) map[string]any {
		called = true
		return map[string]any{"dynamic": true}
	})
	got := w.Data.Get(nilCtx)
	if !called {
		t.Error("expected ChartDataFn callback to be invoked")
	}
	if v, ok := got["dynamic"]; !ok || v != true {
		t.Errorf("expected 'dynamic: true' in resolved data, got %v", got)
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - ChartType
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_ChartType_Static(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").ChartType("area")
	if got := w.Type.Get(nilCtx); got != "area" {
		t.Errorf("expected type %q, got %q", "area", got)
	}
}

func TestChartWidgetResolvable_ChartTypeFn(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").ChartTypeFn(func(_ *ctxWidget.Widget) string {
		return "bar"
	})
	if got := w.Type.Get(nilCtx); got != "bar" {
		t.Errorf("expected type %q, got %q", "bar", got)
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - Label, Hidden, Visible
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_Label_Static(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").Label("Revenue")
	if got := w.GetLabel(nilCtx); got != "Revenue" {
		t.Errorf("expected label %q, got %q", "Revenue", got)
	}
}

func TestChartWidgetResolvable_LabelFn(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").LabelFn(func(_ *ctxWidget.Widget) string {
		return "Dynamic Revenue"
	})
	if got := w.GetLabel(nilCtx); got != "Dynamic Revenue" {
		t.Errorf("expected label %q, got %q", "Dynamic Revenue", got)
	}
}

func TestChartWidgetResolvable_HiddenAndVisible(t *testing.T) {
	yes := func(*ctxWidget.Widget) bool { return true }
	for name, test := range map[string]struct {
		widget *ChartWidgetResolvable[*ctxWidget.Widget]
		hidden bool
	}{
		"default":        {NewChartWidgetResolvable[*ctxWidget.Widget]("chart"), false},
		"Hidden":         {NewChartWidgetResolvable[*ctxWidget.Widget]("chart").Hidden(), true},
		"HiddenFn":       {NewChartWidgetResolvable[*ctxWidget.Widget]("chart").HiddenFn(yes), true},
		"Visible(false)": {NewChartWidgetResolvable[*ctxWidget.Widget]("chart").Visible(false), true},
		"Hidden+Visible": {NewChartWidgetResolvable[*ctxWidget.Widget]("chart").Hidden().Visible(), false},
		"VisibleFn":      {NewChartWidgetResolvable[*ctxWidget.Widget]("chart").VisibleFn(yes), false},
	} {
		if got := test.widget.IsHidden(nilCtx); got != test.hidden {
			t.Errorf("%s: hidden = %v, want %v", name, got, test.hidden)
		}
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - Slug
// -----------------------------------------------------------------------

// A widget's slug starts with "/", which a page puts after its own route.
func TestChartWidgetResolvable_Slug(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("my-chart")
	if w.Slug != "/my-chart" {
		t.Errorf("expected slug %q, got %q", "/my-chart", w.Slug)
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - default data is empty map (not nil)
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_DefaultData_NotNil(t *testing.T) {
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart")
	got := w.Data.Get(nilCtx)
	if got == nil {
		t.Error("expected default data to be an empty map, not nil")
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - chaining
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_Chaining(t *testing.T) {
	data := map[string]any{"x": 1}
	w := NewChartWidgetResolvable[*ctxWidget.Widget]("chart").
		ChartType("line").
		ChartData(data).
		Label("Sales")

	if w.Type.Get(nilCtx) != "line" {
		t.Error("chained ChartType not set")
	}
	if w.Data.Get(nilCtx)["x"] != 1 {
		t.Error("chained ChartData not set")
	}
	if w.GetLabel(nilCtx) != "Sales" {
		t.Error("chained Label not set")
	}
}
