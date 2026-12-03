package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type IconColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	IconColumnCellResolvable[T]
}

func (icc *IconColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxdriver.TableCell[T]](
		ctx, resolvers.IconColumnResolver, icc,
	)
}
