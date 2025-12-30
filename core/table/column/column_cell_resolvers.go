package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterColumnCellResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxDriver.TableCellContext[T]](
		resolvers.TableCellResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *ColumnCellResolvable[T]) (*ColumnCellConcrete[T], error) {
			return &ColumnCellConcrete[T]{
				StateFn:           v.StateCallbackFn,
				CellAttributesMap: v.CellAttributesMap.Get(ctx),
			}, nil
		},
	)
}
