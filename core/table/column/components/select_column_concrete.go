package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type SelectColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	Resolvable *SelectColumnResolvable[T]
}

func (s *SelectColumnConcrete[T]) Resolve(ctx *ctxDriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*SelectColumnConcrete[T], *SelectColumnInstance[T], *ctxDriver.TableCell[T]](
		ctx, resolvers.SelectColumnResolver, s,
	)
}
