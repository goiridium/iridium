package column

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ColumnCellResolvable[T any] struct {
	StateFn           func(val string, ctx *context.TableCellContext[T]) string
	CellAttributesMap util.Resolvable[*context.TableCellContext[T], templ.Attributes]
}

func (ccr *ColumnCellResolvable[T]) Resolve(ctx *context.TableCellContext[T]) *ColumnCellConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *context.TableCellContext[T]](
		ctx, resolvers.TableCellResolver, ccr,
	)
}

type ColumnCellConcrete[T any] struct {
	StateFn           func(val string, ctx *context.TableCellContext[T]) string
	CellAttributesMap templ.Attributes
}
