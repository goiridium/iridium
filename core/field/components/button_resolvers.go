package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	irctx "github.com/iridiumgo/iridium/core/context"
)

func RegisterButtonResolvers[T any]() {
	// Record-scoped action context: ButtonResolvable[*RecordActionContext[T]] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*irctx.RecordActionContext[T]], *ButtonConcrete, *irctx.RecordActionContext[T]](
		resolvers.ButtonResolver,
		func(ctx *irctx.RecordActionContext[T], v *ButtonResolvable[*irctx.RecordActionContext[T]]) (*ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)

	// Generic action context: ButtonResolvable[*ActionContext] -> *ButtonConcrete
	bootstrap.RegisterContextResolver[*ButtonResolvable[*irctx.ActionContext], *ButtonConcrete, *irctx.ActionContext](
		resolvers.ButtonResolver,
		func(ctx *irctx.ActionContext, v *ButtonResolvable[*irctx.ActionContext]) (*ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
}
