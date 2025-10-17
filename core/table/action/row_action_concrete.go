package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/util"
)

type RowActionConcrete[T any] struct {
	actions.ActionConcrete
	HiddenBool                     util.Resolvable[*context.TableRowActionContext[T], bool]
	RequiresConfirmationBool       util.Resolvable[*context.TableRowActionContext[T], bool]
	RequiresConfirmationMessageStr util.Resolvable[*context.TableRowActionContext[T], string]
	Driver                         driver.IDriver[T]
}

func (rac *RowActionConcrete[T]) Resolve(ctx *context.IDContext[T]) *RowActionInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*RowActionConcrete[T], *RowActionInstance[T], *context.IDContext[T]](
		ctx, resolvers.TableRowAction, rac,
	)
}
