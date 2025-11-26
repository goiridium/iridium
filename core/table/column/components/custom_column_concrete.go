package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type CustomColumnConcrete[T core.Model] struct {
	column.ColumConcrete[T]
	CustomColumnCellResolvable[T]
}

func (ccc *CustomColumnConcrete[T]) Resolve(ctx *context.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*CustomColumnConcrete[T], *CustomColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.CustomColumnResolver, ccc,
	)
}
