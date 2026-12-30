package chart

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	return registry.MustResolveTypedView(viewname.ChartWidget, cw)
}
