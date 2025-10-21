package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowContextMenuResolvable[T any] struct {
	Menu menu.MenuResolvable[*context.TableRowActionContext[T]]
}

func NewRowContextMenuResolvable[T any]() *RowContextMenuResolvable[T] {
	return &RowContextMenuResolvable[T]{
		Menu: *menu.NewMenuResolvable[*context.TableRowActionContext[T]](),
	}
}

func (rcmr *RowContextMenuResolvable[T]) Resolve(ctx *context.TableRowActionContext[T]) *RowContextMenuConcrete {
	return bootstrap.MustResolveConcreteWithContext[*RowContextMenuResolvable[T], *RowContextMenuConcrete, *context.TableRowActionContext[T]](
		ctx, resolvers.RowContextMenuResolver, rcmr,
	)
}
