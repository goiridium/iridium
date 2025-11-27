package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ImageColumnConcrete[T core.Model] struct {
	column.ColumConcrete[T, any, any]
	ImageColumnCellResolvable[T]
}

func (icc *ImageColumnConcrete[T]) Resolve(ctx *context.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnConcrete[T], *ImageColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.ImageColumnResolver, icc,
	)
}
