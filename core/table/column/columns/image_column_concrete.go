package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type ImageColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	ImageColumnCellResolvable[T]
}

func (icc *ImageColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxdriver.TableCell[T]](
		firstItemContext(ctx), resolvers.ImageColumnResolver, icc,
	)
}
