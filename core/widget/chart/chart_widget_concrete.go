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
	Data map[string]any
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

func (cw *ChartWidgetConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.ChartWidget, cw)
}
