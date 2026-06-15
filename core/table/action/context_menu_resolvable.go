package action

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowContextMenuResolvable[T core.Model] struct {
	Menu menu.MenuResolvable[*ctxTable.TableRowAction[T], T]
}

func NewRowContextMenuResolvable[T core.Model]() *RowContextMenuResolvable[T] {
	return &RowContextMenuResolvable[T]{
		Menu: *menu.NewMenuResolvable[*ctxTable.TableRowAction[T], T](),
	}
}

func (rcmr *RowContextMenuResolvable[T]) Resolve(ctx *ctxTable.TableRowAction[T]) *RowContextMenuConcrete {
	return bootstrap.MustResolveConcreteWithContext[*RowContextMenuResolvable[T], *RowContextMenuConcrete, *ctxTable.TableRowAction[T]](
		ctx, resolvers.RowContextMenuResolver, rcmr,
	)
}
