package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

type RowActionConcrete[T any] struct {
	actions.ActionConcrete
	RequiresConfirmation        bool
	RequiresConfirmationMessage string
}

func (rac *RowActionConcrete[T]) Resolve(ctx *context.IDContext[T]) *RowActionInstance {
	return bootstrap.MustResolveConcreteWithContext[*RowActionConcrete[T], *RowActionInstance, *context.IDContext[T]](
		ctx, resolvers.TableRowAction, rac,
	)
}
