package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"

	"github.com/iridiumgo/iridium/core/context"
)

func RegisterBadgeColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*BadgeColumnResolvable[T, SearchQuery, SortQuery], *BadgeColumnConcrete[T], *context.ColumnContext](
		resolvers.BadgeColumnResolver,
		func(ctx *context.ColumnContext, v *BadgeColumnResolvable[T, SearchQuery, SortQuery]) (*BadgeColumnConcrete[T], error) {
			return &BadgeColumnConcrete[T]{
				ColumConcrete:             *v.ColumnResolvable.Resolve(ctx),
				BadgeColumnCellResolvable: v.BadgeColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *context.TableCellContext[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *context.TableCellContext[T], v *BadgeColumnConcrete[T]) (*BadgeColumnInstance[T], error) {
			return &BadgeColumnInstance[T]{
				ColumnInstance: *v.ColumConcrete.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *context.TableCellContext[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *context.TableCellContext[T], v *BadgeColumnCellResolvable[T]) (*BadgeColumnCellConcrete, error) {
			return &BadgeColumnCellConcrete{
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				VariantStr:     v.VariantStr.Get(ctx),
				CustomColorStr: v.CustomColorStr.Get(ctx),
			}, nil
		},
	)
}
