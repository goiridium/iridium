package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type TextColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	TextColumnCellResolvable[T]
}

func (tcc *TextColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxdriver.TableCell[T]](
		ctx, resolvers.TextColumnResolver, tcc,
	)
}
