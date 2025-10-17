package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
)

type RowActionConcrete[T any] struct {
	actions.ActionConcrete
	HiddenBool                  bool
	RequiresConfirmation        bool
	RequiresConfirmationMessage string
}

func (rac *RowActionConcrete[T]) Resolve(ctx *context.IDContext[T]) *RowActionInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*RowActionConcrete[T], *RowActionInstance[T], *context.IDContext[T]](
		ctx, resolvers.TableRowAction, rac,
	)
}
