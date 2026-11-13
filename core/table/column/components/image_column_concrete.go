package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type ImageColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	ImageColumnCellResolvable[T]
}

func (icc *ImageColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.ImageColumnResolver, icc,
	)
}
