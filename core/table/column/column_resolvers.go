package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerColumnResolverOnce[*ColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumnConcrete[T], *ctxDriver.Column](
		resolvers.BaseColumnResolver,
		func(ctx *ctxDriver.Column, rc *ColumnResolvable[T, SearchQuery, SortQuery]) (*ColumnConcrete[T], error) {
			return &ColumnConcrete[T]{
				ColumnCellResolvable:       rc.ColumnCellResolvable,
				Key:                        rc.Key,
				RelationshipNameStr:        rc.RelationshipNameStr,
				LabelStr:                   rc.LabelStr.Get(ctx),
				TooltipStr:                 rc.TooltipStr.Get(ctx),
				SortableBool:               rc.SortableBool.Get(ctx),
				SearchableBool:             rc.SearchableBool.Get(ctx),
				ToggleableBool:             rc.ToggleableBool,
				HiddenByDefaultBool:        rc.HiddenByDefaultBool,
				ResizableBool:              rc.ResizableBool,
				MaxTextWidthPxInt:          rc.MaxTextWidthPxInt,
				SearchQueryFn:              rc.SearchQueryFn,
				SortQueryFn:                rc.SortQueryFn,
				UsingCustomSearchQueryBool: rc.UsingCustomSearchQueryBool,
				UsingCustomSortQueryBool:   rc.UsingCustomSortQueryBool,
				WidthStr:                   "w-4",
			}, nil
		},
	)

	bootstrap.RegisterContextResolver[*ColumnConcrete[T], *ColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.BaseColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *ColumnConcrete[T]) (*ColumnInstance[T], error) {
			return &ColumnInstance[T]{
				ColumnConcrete:     *v,
				ColumnCellConcrete: *v.ColumnCellResolvable.Resolve(ctx),
				ValueStr:           ctx.Value,
			}, nil
		},
	)
}
