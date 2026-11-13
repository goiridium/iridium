package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type BadgeColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	BadgeColumnCellResolvable[T]
}

func (bcc *BadgeColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.BadgeColumnResolver, bcc,
	)
}
