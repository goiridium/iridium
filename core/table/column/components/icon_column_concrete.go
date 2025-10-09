package components

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type IconColumnConcrete[T any] struct {
	column.ColumConcrete[T]
	IconObj *icon.Icon
}

func (icc *IconColumnConcrete[T]) Resolve(ctx *context.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*IconColumnConcrete[T], *IconColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.IconColumnResolver, icc,
	)
}
