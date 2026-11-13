package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type TextColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	TextColumnCellResolvable[T]
}

func (tcc *TextColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.TextColumnResolver, tcc,
	)
}
