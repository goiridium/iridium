package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type CustomColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	CustomColumnCellResolvable[T]
}

func (ccc *CustomColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*CustomColumnConcrete[T], *CustomColumnInstance[T], *ctxdriver.TableCell[T]](
		ctx, resolvers.CustomColumnResolver, ccc,
	)
}
