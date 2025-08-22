package stats

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
)

// Stat Card Group

type ResolvableStatsWidget struct {
	widget.ResolvableWidget
	Stats []ResolvableStat
}

func (rsw *ResolvableStatsWidget) Resolve(ctx *context.WidgetContext) *ConcreteStatWidget {
	var stats = make([]ConcreteStat, 0)
	for _, stat := range rsw.Stats {
		stats = append(stats, *stat.Resolve(ctx))
	}

	return &ConcreteStatWidget{
		ConcreteWidget: *rsw.ResolvableWidget.Resolve(ctx),
		Stats:          stats,
	}
}

// Stat Cards

type ResolvableStat struct {
	Name        string
	Title       util.Resolvable[context.WidgetContext, string]
	Description util.Resolvable[context.WidgetContext, string]
	Icon        util.Resolvable[context.WidgetContext, string]
}

func (rs *ResolvableStat) Resolve(ctx *context.WidgetContext) *ConcreteStat {
	return &ConcreteStat{
		Name:        rs.Name,
		Title:       rs.Title.Get(ctx),
		Description: rs.Description.Get(ctx),
		Icon:        rs.Icon.Get(ctx),
	}
}
