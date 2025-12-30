package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterBadgeColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*BadgeColumnResolvable[T, SearchQuery, SortQuery], *BadgeColumnConcrete[T], *ctxDriver.ColumnContext](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.ColumnContext, v *BadgeColumnResolvable[T, SearchQuery, SortQuery]) (*BadgeColumnConcrete[T], error) {
			return &BadgeColumnConcrete[T]{
				ColumConcrete:             *v.ColumnResolvable.Resolve(ctx),
				BadgeColumnCellResolvable: v.BadgeColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *ctxDriver.TableCellContext[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *BadgeColumnConcrete[T]) (*BadgeColumnInstance[T], error) {
			return &BadgeColumnInstance[T]{
				ColumnInstance: *v.ColumConcrete.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *BadgeColumnCellResolvable[T]) (*BadgeColumnCellConcrete, error) {
			return &BadgeColumnCellConcrete{
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				VariantStr:     v.VariantStr.Get(ctx),
				CustomColorStr: v.CustomColorStr.Get(ctx),
			}, nil
		},
	)
}
