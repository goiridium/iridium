package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/registry"
)

type SelectColumnConcrete[T core.Model] struct {
	column.ColumnConcrete[T]
	Resolvable *SelectColumnResolvable[T]
}

func (s *SelectColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) column.IColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*SelectColumnConcrete[T], *SelectColumnInstance[T], *ctxdriver.TableCell[T]](
		firstItemContext(ctx), resolvers.SelectColumnResolver, s,
	)
}
