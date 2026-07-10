package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type SelectColumnConcrete[T core.Model, SearchQuery any, SortQuery any] struct {
	column.ColumnConcrete[T]
	Resolvable *SelectColumnResolvable[T, SearchQuery, SortQuery]
}

func (s *SelectColumnConcrete[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*SelectColumnConcrete[T, SearchQuery, SortQuery], *SelectColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.SelectColumnResolver, s,
	)
}
