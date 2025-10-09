package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterBadgeColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*BadgeColumnResolvable[T], *BadgeColumnConcrete, *context.ColumnContext](
		resolvers.BadgeColumnResolver,
		func(ctx *context.ColumnContext, v *BadgeColumnResolvable[T]) (*BadgeColumnConcrete, error) {
			return &BadgeColumnConcrete{
				ColumConcrete:  *v.ColumnResolvable.Resolve(ctx),
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				VariantStr:     v.VariantStr.Get(ctx),
				CustomColorStr: v.CustomColorStr.Get(ctx),
			}, nil
		},
	)
}
