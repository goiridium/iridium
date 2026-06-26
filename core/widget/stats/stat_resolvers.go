package stats

import (
	"sync"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

var statResolversOnce sync.Once

func RegisterStatResolvers() {
	statResolversOnce.Do(func() {
		bootstrap.RegisterContextResolver[*StatResolvable, *StatConcrete, *ctxWidget.Widget](
			resolvers.StatResolver, func(ctx *ctxWidget.Widget, v *StatResolvable) (*StatConcrete, error) {
				return &StatConcrete{
					Name:        v.Name,
					Title:       v.TitleStr.Get(ctx),
					Description: v.DescriptionStr.Get(ctx),
					Icon:        v.IconObj.Get(ctx),
				}, nil
			},
		)
	})
}
