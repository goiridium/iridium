package stats

import (
	"sync"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/internal/registry"
)

var statResolversOnce sync.Once

func RegisterStatResolvers() {
	statResolversOnce.Do(func() {
		registry.RegisterContextResolver[*StatResolvable, *StatConcrete, *ctxWidget.Widget](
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
