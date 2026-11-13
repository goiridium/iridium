package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type IconColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	IconColumnCellResolvable[T]
}

func (icc *IconColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.IconColumnResolver, icc,
	)
}
