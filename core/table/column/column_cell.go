package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/util"
)

type ColumnCellResolvable[T core.Model] struct {
	StateCallbackFn   func(val string, ctx *ctxDriver.TableCellContext[T]) string
	CellAttributesMap util.Resolvable[*ctxDriver.TableCellContext[T], templ.Attributes]
}

func (ccr *ColumnCellResolvable[T]) Resolve(ctx *ctxDriver.TableCellContext[T]) *ColumnCellConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxDriver.TableCellContext[T]](
		ctx, resolvers.TableCellResolver, ccr,
	)
}

type ColumnCellConcrete[T core.Model] struct {
	StateFn           func(val string, ctx *ctxDriver.TableCellContext[T]) string
	CellAttributesMap templ.Attributes
}
