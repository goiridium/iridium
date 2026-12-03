package column

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterColumnCellResolvers[T core.Model]() {
	registerColumnResolverOnce[*ColumnCellResolvable[T]](func() {
		registerColumnCellResolvers[T]()
	})
}

func registerColumnCellResolvers[T core.Model]() {
	registry.RegisterContextResolver[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxdriver.TableCell[T]](
		resolvers.TableCellResolver,
		func(ctx *ctxdriver.TableCell[T], v *ColumnCellResolvable[T]) (*ColumnCellConcrete[T], error) {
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
