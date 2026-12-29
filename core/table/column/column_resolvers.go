package column

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterColumnResolvers[T core.Model]() {
	registerColumnResolverOnce[*ColumnResolvable[T]](func() {
		registerColumnResolvers[T]()
	})
}

func registerColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*ColumnResolvable[T], *ColumnConcrete[T], *ctxdriver.Column](
		resolvers.BaseColumnResolver,
		func(ctx *ctxdriver.Column, rc *ColumnResolvable[T]) (*ColumnConcrete[T], error) {
			return &ColumnConcrete[T]{
				ColumnCellResolvable: rc.ColumnCellResolvable,
				Key:                  rc.Key,
				RelationshipNameStr:  rc.RelationshipNameStr,
				LabelStr:             rc.LabelStr.Get(ctx),
				TooltipStr:           rc.TooltipStr.Get(ctx),
				SortableBool:         rc.SortableBool.Get(ctx),
				SearchableBool:       rc.SearchableBool.Get(ctx),
				ToggleableBool:       rc.ToggleableBool,
				HiddenByDefaultBool:  rc.HiddenByDefaultBool,
				ResizableBool:        rc.ResizableBool,
				MaxTextWidthPxInt:    rc.MaxTextWidthPxInt,
				NumericBool:          rc.NumericBool,
			}, nil
		},
	)

	registry.RegisterContextResolver[*ColumnConcrete[T], *ColumnInstance[T], *ctxdriver.TableCell[T]](
		resolvers.BaseColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *ColumnConcrete[T]) (*ColumnInstance[T], error) {
			instance := &ColumnInstance[T]{
				ColumnConcrete:     *v,
				ColumnCellConcrete: *v.ColumnCellResolvable.Resolve(ctx),
				ValueStr:           ctx.Value,
			}
			if len(ctx.Values) > 1 {
				instance.ValuesArr = ctx.Values
			}
			return instance, nil
		},
	)
}
