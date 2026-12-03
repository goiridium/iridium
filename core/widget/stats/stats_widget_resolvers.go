package stats

import (
	"net/http"
	"sync"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
)

var statsWidgetResolversOnce sync.Once

func RegisterStatsWidgetResolvable() {
	statsWidgetResolversOnce.Do(func() {
		widget.RegisterWidgetResolversWithContext[*ctxwidget.Widget]()
		registry.RegisterContextFactory[*StatsWidgetResolvable, *ctxwidget.Widget](
			resolvers.StatsWidgetResolver,
			func(w http.ResponseWriter, r *http.Request, v *StatsWidgetResolvable) (*ctxwidget.Widget, error) {
				return ctxwidget.NewWidgetContext(r, w), nil
			},
		)

		registry.RegisterContextResolver[*StatsWidgetResolvable, *StatsWidgetConcrete, *ctxwidget.Widget](
			resolvers.StatsWidgetResolver,
			func(ctx *ctxwidget.Widget, v *StatsWidgetResolvable) (*StatsWidgetConcrete, error) {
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
