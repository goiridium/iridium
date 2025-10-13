package actions

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ActionResolvable[Context context.CustomContext] struct {
	ActionRouting[Context]
	TextStr       util.Resolvable[Context, string]
	AttributesMap util.Resolvable[Context, map[string]any]
}

func (ar *ActionResolvable[Context]) Resolve(ctx Context) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ActionResolvable[Context], *ActionConcrete, Context](
		ctx, resolvers.BaseActionResolver, ar,
	)
}
