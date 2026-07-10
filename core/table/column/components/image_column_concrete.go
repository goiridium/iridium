package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ImageColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	ImageColumnCellResolvable[T]
}

func (icc *ImageColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.ImageColumnResolver, icc,
	)
}
