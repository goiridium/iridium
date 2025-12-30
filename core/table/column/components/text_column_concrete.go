package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TextColumnConcrete[T core.Model] struct {
	column.ColumConcrete[T]
	TextColumnCellResolvable[T]
}

func (tcc *TextColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxDriver.TableCellContext[T]](
		ctx, resolvers.TextColumnResolver, tcc,
	)
}
