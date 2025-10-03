package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterTabResolvers[T any]() {
	bootstrap.RegisterContextResolver[*TabResolvable[T], *TabConcrete, *context.FieldContext[T]](
		resolvers.TabResolver, func(ctx *context.FieldContext[T], v *TabResolvable[T]) (*TabConcrete, error) {
			return &TabConcrete{
				KeyStr:     v.KeyStr,
				TitleStr:   v.TitleStr.Get(ctx),
				ContentArr: v.ContentArr.Get(ctx),
			}, nil
		},
	)
}
