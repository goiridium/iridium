package stats

import (
	"net/http"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/widget"
)

var statsWidgetResolversOnce sync.Once

func RegisterStatsWidgetResolvable() {
	statsWidgetResolversOnce.Do(func() {
		widget.RegisterWidgetResolversWithContext[*ctxWidget.Widget]()
		bootstrap.RegisterContextFactory[*StatsWidgetResolvable, *ctxWidget.Widget](
			resolvers.StatsWidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *StatsWidgetResolvable) (*ctxWidget.Widget, error) {
				return ctxWidget.NewWidgetContext(r, w), nil
			},
		)

		bootstrap.RegisterContextResolver[*StatsWidgetResolvable, *StatsWidgetConcrete, *ctxWidget.Widget](
			resolvers.StatsWidgetResolver,
			func(ctx *ctxWidget.Widget, v *StatsWidgetResolvable) (*StatsWidgetConcrete, error) {
				var stats = make([]StatConcrete, 0)
				for _, stat := range v.StatsArr {
					stats = append(stats, *stat.Resolve(ctx))
				}

				// Todo - sometime in the future we may want each widget have its own context for resolution. Not today though.
				return &StatsWidgetConcrete{
					WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
					Stats:          stats,
				}, nil
			},
		)
	})
}
