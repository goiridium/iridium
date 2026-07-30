package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type SelectColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	Resolvable *SelectColumnResolvable[T]
}

func (s *SelectColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*SelectColumnConcrete[T], *SelectColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.SelectColumnResolver, s,
	)
}
