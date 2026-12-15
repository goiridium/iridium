package chart

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxwidget"
)

// nilCtx is a zero-value context sufficient for testing static values.
var nilCtx = (*ctxwidget.Widget)(nil)

// -----------------------------------------------------------------------
// ChartWidgetResolvable - ChartData
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_ChartData_Static(t *testing.T) {
	data := map[string]any{"series": []int{1, 2, 3}}
	w := New[*ctxwidget.Widget]("chart").ChartData(data)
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
	w := New[*ctxwidget.Widget]("chart").ChartDataFn(func(_ *ctxwidget.Widget) (map[string]any, error) {
		called = true
		return map[string]any{"dynamic": true}, nil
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
	w := New[*ctxwidget.Widget]("chart").ChartType("area")
	if got := w.Type.Get(nilCtx); got != "area" {
		t.Errorf("expected type %q, got %q", "area", got)
	}
}

func TestChartWidgetResolvable_ChartTypeFn(t *testing.T) {
	w := New[*ctxwidget.Widget]("chart").ChartTypeFn(func(_ *ctxwidget.Widget) (string, error) {
		return "bar", nil
	})
	if got := w.Type.Get(nilCtx); got != "bar" {
		t.Errorf("expected type %q, got %q", "bar", got)
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - Label, Hidden, Visible
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_Label_Static(t *testing.T) {
	w := New[*ctxwidget.Widget]("chart").Label("Revenue")
	if got := w.GetLabel(nilCtx); got != "Revenue" {
		t.Errorf("expected label %q, got %q", "Revenue", got)
	}
}

func TestChartWidgetResolvable_LabelFn(t *testing.T) {
	w := New[*ctxwidget.Widget]("chart").LabelFn(func(_ *ctxwidget.Widget) (string, error) {
		return "Dynamic Revenue", nil
	})
	if got := w.GetLabel(nilCtx); got != "Dynamic Revenue" {
		t.Errorf("expected label %q, got %q", "Dynamic Revenue", got)
	}
}

func TestChartWidgetResolvable_HiddenAndVisible(t *testing.T) {
	yes := func(*ctxwidget.Widget) (bool, error) { return true, nil }
	for name, test := range map[string]struct {
		widget *ChartWidgetResolvable[*ctxwidget.Widget]
		hidden bool
	}{
		"default":        {New[*ctxwidget.Widget]("chart"), false},
		"Hidden":         {New[*ctxwidget.Widget]("chart").Hidden(), true},
		"HiddenFn":       {New[*ctxwidget.Widget]("chart").HiddenFn(yes), true},
		"Visible(false)": {New[*ctxwidget.Widget]("chart").Visible(false), true},
		"Hidden+Visible": {New[*ctxwidget.Widget]("chart").Hidden().Visible(), false},
		"VisibleFn":      {New[*ctxwidget.Widget]("chart").VisibleFn(yes), false},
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
	w := New[*ctxwidget.Widget]("my-chart")
	if w.Slug != "/my-chart" {
		t.Errorf("expected slug %q, got %q", "/my-chart", w.Slug)
	}
}

// -----------------------------------------------------------------------
// ChartWidgetResolvable - default data is empty map (not nil)
// -----------------------------------------------------------------------

func TestChartWidgetResolvable_DefaultData_NotNil(t *testing.T) {
	w := New[*ctxwidget.Widget]("chart")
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
	w := New[*ctxwidget.Widget]("chart").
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
