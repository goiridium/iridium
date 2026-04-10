package stats

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"

	"net/http"
)

type StatsWidgetResolvable struct {
	// TODO - for now restricting just to widget context. Though this should be adapted to allow for other contexts in when
	// widgets are revisited in the future. (Do this by adding a Context generic var obviously)
	widget.WidgetResolvable[*ctxWidget.Widget]
	StatsArr []*StatResolvable
}

func NewStatsWidgetResolvable(slug string) *StatsWidgetResolvable {
	return &StatsWidgetResolvable{
		WidgetResolvable: *widget.NewResolvableWidget[*ctxWidget.Widget](slug),
	}
}

// Stats sets the stat items to display in the widget.
func (rsw *StatsWidgetResolvable) Stats(stats ...*StatResolvable) *StatsWidgetResolvable {
	rsw.StatsArr = stats
	return rsw
}

func (rsw *StatsWidgetResolvable) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*StatsWidgetResolvable, *StatsWidgetConcrete, *ctxWidget.Widget](
		w, r, resolvers.StatsWidgetResolver, rsw,
	)
}

func (rsw *StatsWidgetResolvable) Resolve(ctx *ctxWidget.Widget) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*StatsWidgetResolvable, *StatsWidgetConcrete, *ctxWidget.Widget](
		ctx, resolvers.StatsWidgetResolver, rsw,
	)
}

func (rsw *StatsWidgetResolvable) RegisterRoutes(mux wrapper.IMux) {

}

func (rsw *StatsWidgetResolvable) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	// return util.UnwrapComponent(bootstrap.ResolveToComponent(w, r, bootstrap.StatsWidgetResolver, bootstrap.StatsWidget, rsw))
	return templ.NopComponent
}
