package stats

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterStatsWidgetResolvable() {
	bootstrap.RegisterContextFactory[*StatsWidgetResolvable, *context.Widget](
		resolvers.StatsWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v *StatsWidgetResolvable) (*context.Widget, error) {
			return context.NewWidgetContext(r, w), nil
		},
	)

	bootstrap.RegisterContextResolver[*StatsWidgetResolvable, *StatsWidgetConcrete, *context.Widget](
		resolvers.StatsWidgetResolver,
		func(ctx *context.Widget, v *StatsWidgetResolvable) (*StatsWidgetConcrete, error) {
			var stats = make([]StatConcrete, 0)
			for _, stat := range v.Stats {
				stats = append(stats, *stat.Resolve(ctx))
			}

			// Todo - sometime in the future we may want each widget have its own context for resolution. Not today though.
			return &StatsWidgetConcrete{
				WidgetConcrete: *v.WidgetResolvable.Resolve(ctx),
				Stats:          stats,
			}, nil
		},
	)
}
