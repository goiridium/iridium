package stats

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"

	"net/http"
)

type StatsWidgetResolvable struct {
	// TODO - for now restricting just to widget context. Though this should be adapted to allow for other contexts in when
	// widgets are revisited in the future. (Do this by adding a Context generic var obviously)
	widget.WidgetResolvable[*context.WidgetContext]
	Stats []StatResolvable
}

func NewStatsWidgetResolvable(slug string) *StatsWidgetResolvable {
	return &StatsWidgetResolvable{
		WidgetResolvable: *widget.NewResolvableWidget[*context.WidgetContext](slug),
	}
}

func (rsw *StatsWidgetResolvable) SetStats(stats ...StatResolvable) *StatsWidgetResolvable {
	rsw.Stats = stats
	return rsw
}

func (rsw *StatsWidgetResolvable) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*StatsWidgetResolvable, *StatsWidgetConcrete, *context.WidgetContext](
		w, r, resolvers.StatsWidgetResolver, rsw,
	)
}

func (rsw *StatsWidgetResolvable) Resolve(ctx *context.WidgetContext) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*StatsWidgetResolvable, *StatsWidgetConcrete, *context.WidgetContext](
		ctx, resolvers.StatsWidgetResolver, rsw,
	)
}

func (rsw *StatsWidgetResolvable) RegisterRoutes(mux wrapper.IMux) {

}

func (rsw *StatsWidgetResolvable) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	// return util.UnwrapComponent(bootstrap.ResolveToComponent(w, r, bootstrap.StatsWidgetResolver, bootstrap.StatsWidget, rsw))
	return templ.NopComponent
}
