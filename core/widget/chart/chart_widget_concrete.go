package chart

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

type ChartWidgetConcrete struct {
	widget.WidgetConcrete
	Type    string
	Options map[string]any
	Data    map[string]any
}

func NewConcreteChartWidget(slug string) *ChartWidgetConcrete {
	return &ChartWidgetConcrete{
		WidgetConcrete: *widget.NewConcreteWidget(slug),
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

func (cw *ChartWidgetConcrete) SetOptions(options map[string]any) *ChartWidgetConcrete {
	cw.Options = options
	return cw
}

func (cw *ChartWidgetConcrete) GetChartJSOptions() map[string]any {
	return map[string]any{
		"type":    cw.Type,
		"data":    cw.Data,
		"options": cw.Options,
	}
}

func (cw *ChartWidgetConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[widget.WidgetConcrete](views.ChartWidget, cw))
}
