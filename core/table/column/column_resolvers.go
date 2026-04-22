package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ColumnResolvable[T, SearchQuery, SortQuery], *ColumConcrete[T], *ctxDriver.Column](
		resolvers.BaseColumnResolver,
		func(ctx *ctxDriver.Column, rc *ColumnResolvable[T, SearchQuery, SortQuery]) (*ColumConcrete[T], error) {
			return &ColumConcrete[T]{
				ColumnCellResolvable:       rc.ColumnCellResolvable,
				Key:                        rc.Key,
				RelationshipNameStr:        rc.RelationshipNameStr,
				LabelStr:                   rc.LabelStr.Get(ctx),
				SortableBool:               rc.SortableBool.Get(ctx),
				SearchableBool:             rc.SearchableBool.Get(ctx),
				ToggleableBool:             rc.ToggleableBool,
				HiddenByDefaultBool:        rc.HiddenByDefaultBool,
				SearchQueryFn:              rc.SearchQueryFn,
				SortQueryFn:                rc.SortQueryFn,
				UsingCustomSearchQueryBool: rc.UsingCustomSearchQueryBool,
				UsingCustomSortQueryBool:   rc.UsingCustomSortQueryBool,
				WidthStr:                   "w-4",
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*ColumConcrete[T], *ColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.BaseColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *ColumConcrete[T]) (*ColumnInstance[T], error) {
			cellValue := ctx.Value
			if v.StateCallbackFn != nil {
				cellValue = v.StateCallbackFn(cellValue, ctx)
			}
			return &ColumnInstance[T]{
				ColumConcrete:      *v,
				ColumnCellConcrete: *v.ColumnCellResolvable.Resolve(ctx),
				ValueStr:           cellValue,
			}, nil
		},
	)
}
