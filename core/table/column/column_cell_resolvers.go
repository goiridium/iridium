package column

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
)

func RegisterColumnCellResolvers[T core.Model]() {
	registerColumnResolverOnce[*ColumnCellResolvable[T]](func() {
		registerColumnCellResolvers[T]()
	})
}

func registerColumnCellResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxDriver.TableCell[T]](
		resolvers.TableCellResolver,
		func(ctx *ctxDriver.TableCell[T], v *ColumnCellResolvable[T]) (*ColumnCellConcrete[T], error) {
			return &ColumnCellConcrete[T]{
				StateFn:               v.StateCallbackFn,
				ClickToCopyBool:       v.ClickToCopyBool,
				CellTooltipStr:        v.CellTooltipStr.Get(ctx),
				CellAttributesMap:     v.CellAttributesMap.Get(ctx),
				ComponentAttributeMap: v.ComponentAttributeMap.Get(ctx),
			}, nil
		},
	)
}
