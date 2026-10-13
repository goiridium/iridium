package chart

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/widget"
)

type ChartWidgetConcrete struct {
	widget.WidgetConcrete
	Type string
	// Options is not read by the chart view, which builds the ApexCharts
	// configuration itself.
	//
	// Deprecated: it has no effect.
	Options map[string]any
	Data    map[string]any
}

func NewChartWidgetConcrete(slug string) *ChartWidgetConcrete {
	return &ChartWidgetConcrete{
		WidgetConcrete: *widget.NewWidgetConcrete(slug),
	}
}

func (cw *ChartWidgetConcrete) SetType(t string) *ChartWidgetConcrete {
	cw.Type = t
	return cw
}

func (cw *ChartWidgetConcrete) SetData(data map[string]any) *ChartWidgetConcrete {
	cw.Data = data
	return cw
}

// SetOptions sets Options, which the chart view doesn't read.
//
// Deprecated: it has no effect.
func (cw *ChartWidgetConcrete) SetOptions(options map[string]any) *ChartWidgetConcrete {
	cw.Options = options
	return cw
}

// GetChartJSOptions returns a Chart.js-style configuration that nothing uses;
// charts render with ApexCharts.
//
// Deprecated: nothing reads it.
func (cw *ChartWidgetConcrete) GetChartJSOptions() map[string]any {
	return map[string]any{
		"type":    cw.Type,
		"data":    cw.Data,
		"options": cw.Options,
	}
}

func (cw *ChartWidgetConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.ChartWidget, cw)
}
