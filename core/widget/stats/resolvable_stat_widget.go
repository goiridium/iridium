package stats

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/network/wrapper"

	"net/http"
)

// Stat Card GroupStr

type ResolvableStatsWidget struct {
	widget.ResolvableWidget
	Stats []ResolvableStat
}

func NewResolvableStatsWidget(slug string) *ResolvableStatsWidget {
	return &ResolvableStatsWidget{
		ResolvableWidget: *widget.NewResolvableWidget(slug),
	}
}

func (rsw *ResolvableStatsWidget) SetStats(stats ...ResolvableStat) *ResolvableStatsWidget {
	rsw.Stats = stats
	return rsw
}

func (rsw *ResolvableStatsWidget) Resolve(ctx *context.WidgetContext) widget.IConcreteWidget {
	var stats = make([]ConcreteStat, 0)
	for _, stat := range rsw.Stats {
		stats = append(stats, *stat.Resolve(ctx))
	}

	return &ConcreteStatWidget{
		ConcreteWidget: *rsw.ResolvableWidget.Resolve(ctx),
		Stats:          stats,
	}
}

func (rsw *ResolvableStatsWidget) RegisterRoutes(mux wrapper.Mux) {

}

func (rsw *ResolvableStatsWidget) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	// return util.UnwrapComponent(bootstrap.ResolveToComponent(w, r, bootstrap.StatsWidgetResolver, bootstrap.StatsWidget, rsw))
	return templ.NopComponent
}

// Stat Cards

type ResolvableStat struct {
	Name        string
	Title       util.Resolvable[context.WidgetContext, string]
	Description util.Resolvable[context.WidgetContext, string]
	Icon        util.Resolvable[context.WidgetContext, *icon.Icon]
}

func NewResolvableStat(name string) *ResolvableStat {
	return &ResolvableStat{
		Name: name,
	}
}

func (rs *ResolvableStat) SetTitle(title any) *ResolvableStat {
	util.SetFieldValue(&rs.Title, title)
	return rs
}

func (rs *ResolvableStat) SetDescription(description any) *ResolvableStat {
	util.SetFieldValue(&rs.Description, description)
	return rs
}

func (rs *ResolvableStat) SetIcon(icon any) *ResolvableStat {
	util.SetFieldValue(&rs.Icon, icon)
	return rs
}

func (rs *ResolvableStat) Resolve(ctx *context.WidgetContext) *ConcreteStat {
	return &ConcreteStat{
		Name:        rs.Name,
		Title:       rs.Title.Get(ctx),
		Description: rs.Description.Get(ctx),
		Icon:        rs.Icon.Get(ctx),
	}
}
