package stats

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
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
