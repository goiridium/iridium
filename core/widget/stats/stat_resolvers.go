package stats

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterStatResolvers() {
	bootstrap.RegisterContextResolver[*StatResolvable, *StatConcrete, *context.WidgetContext](
		resolvers.StatResolver, func(ctx *context.WidgetContext, v *StatResolvable) (*StatConcrete, error) {
			return &StatConcrete{
				Name:        v.Name,
				Title:       v.Title.Get(ctx),
				Description: v.Description.Get(ctx),
				Icon:        v.Icon.Get(ctx),
			}, nil
		},
	)
}
