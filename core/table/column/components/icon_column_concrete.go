package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnConcrete[T core.Model] struct {
	column.ColumConcrete[T]
	IconColumnCellResolvable[T]
}

func (icc *IconColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxDriver.TableCellContext[T]](
		ctx, resolvers.IconColumnResolver, icc,
	)
}
