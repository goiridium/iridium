package chart

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

type ConcreteChartWidget struct {
	widget.ConcreteWidget
	Type    string
	Options map[string]any
	Data    map[string]any
}

func NewConcreteChartWidget(slug string) *ConcreteChartWidget {
	return &ConcreteChartWidget{
		ConcreteWidget: *widget.NewConcreteWidget(slug),
	}
}

func (cw *ConcreteChartWidget) SetType(t string) *ConcreteChartWidget {
	cw.Type = t
	return cw
}

func (cw *ConcreteChartWidget) SetData(data map[string]any) *ConcreteChartWidget {
	cw.Data = data
	return cw
}

func (cw *ConcreteChartWidget) SetOptions(options map[string]any) *ConcreteChartWidget {
	cw.Options = options
	return cw
}

func (cw *ConcreteChartWidget) GetChartJSOptions() map[string]any {
	return map[string]any{
		"type":    cw.Type,
		"data":    cw.Data,
		"options": cw.Options,
	}
}

func (cw *ConcreteChartWidget) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[widget.ConcreteWidget](views.ChartWidget, cw))
}
