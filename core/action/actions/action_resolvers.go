package actions

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterActionResolver[Context context.CustomContext]() {
	bootstrap.RegisterContextResolver[*ActionResolvable[Context], *ActionConcrete, Context](
		resolvers.BaseActionResolver, func(ctx Context, ar *ActionResolvable[Context]) (*ActionConcrete, error) {
			logger.Warn("PATH %s", ar.SlugStr)
			return &ActionConcrete{
				ButtonObj:   *ar.ButtonObj.ResolveToConcrete(ctx),
				ActionRoute: ar.ActionRoute,
			}, nil
		},
	)
}
