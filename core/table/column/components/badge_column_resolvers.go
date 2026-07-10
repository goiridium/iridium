package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterBadgeColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*BadgeColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerBadgeColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerBadgeColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*BadgeColumnResolvable[T, SearchQuery, SortQuery], *BadgeColumnConcrete[T], *ctxDriver.Column](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.Column, v *BadgeColumnResolvable[T, SearchQuery, SortQuery]) (*BadgeColumnConcrete[T], error) {
			return &BadgeColumnConcrete[T]{
				ColumnConcrete:            *v.ColumnResolvable.Resolve(ctx),
				BadgeColumnCellResolvable: v.BadgeColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *BadgeColumnConcrete[T]) (*BadgeColumnInstance[T], error) {
			return &BadgeColumnInstance[T]{
				ColumnInstance: *v.ColumnConcrete.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *BadgeColumnCellResolvable[T]) (*BadgeColumnCellConcrete, error) {
			return &BadgeColumnCellConcrete{
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				VariantStr:     v.VariantStr.Get(ctx),
				CustomColorStr: v.CustomColorStr.Get(ctx),
			}, nil
		},
	)
}
