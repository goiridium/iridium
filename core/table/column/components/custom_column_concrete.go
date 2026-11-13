package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type CustomColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	CustomColumnCellResolvable[T]
}

func (ccc *CustomColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*CustomColumnConcrete[T], *CustomColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.CustomColumnResolver, ccc,
	)
}
