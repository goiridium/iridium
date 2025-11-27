package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table/column"
)

type BadgeColumnConcrete[T core.Model] struct {
	column.ColumConcrete[T, any, any]
	BadgeColumnCellResolvable[T]
}

func (bcc *BadgeColumnConcrete[T]) Resolve(ctx *context.TableCellContext[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.BadgeColumnResolver, bcc,
	)
}
