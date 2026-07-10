package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	IconColumnCellResolvable[T]
}

func (icc *IconColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.IconColumnResolver, icc,
	)
}
