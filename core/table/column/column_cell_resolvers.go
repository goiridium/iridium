package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterColumnCellResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *context.TableCellContext[T]](
		resolvers.TableCellResolver,
		func(ctx *context.TableCellContext[T], v *ColumnCellResolvable[T]) (*ColumnCellConcrete[T], error) {
			return &ColumnCellConcrete[T]{
				StateFn:           v.StateCallbackFn,
				CellAttributesMap: v.CellAttributesMap.Get(ctx),
			}, nil
		},
	)
}
