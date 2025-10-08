package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterColumnCellResolvers[T any]() {
	bootstrap.RegisterContextResolver[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *context.TableCellContext[T]](
		resolvers.TableCellResolver,
		func(ctx *context.TableCellContext[T], v *ColumnCellResolvable[T]) (*ColumnCellConcrete[T], error) {
			logger.Debug("%v", v.StateCallbackFn == nil)
			return &ColumnCellConcrete[T]{
				StateFn:           v.StateCallbackFn,
				CellAttributesMap: v.CellAttributesMap.Get(ctx),
			}, nil
		},
	)
}
