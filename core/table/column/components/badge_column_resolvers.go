package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterBadgeColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*BadgeColumnResolvable[T]](func() {
		registerBadgeColumnResolvers[T]()
	})
}

func registerBadgeColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*BadgeColumnResolvable[T], *BadgeColumnConcrete[T], *ctxDriver.Column](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.Column, v *BadgeColumnResolvable[T]) (*BadgeColumnConcrete[T], error) {
			return &BadgeColumnConcrete[T]{
				ColumnConcrete:            *v.ColumnResolvable.Resolve(ctx),
				BadgeColumnCellResolvable: v.BadgeColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	registry.RegisterContextResolver[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *BadgeColumnConcrete[T]) (*BadgeColumnInstance[T], error) {
			return &BadgeColumnInstance[T]{
				ColumnInstance:          *v.ColumnConcrete.Resolve(ctx),
				BadgeColumnCellConcrete: *v.BadgeColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxDriver.TableCell[T]](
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

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(views.BadgeColumn, (*BadgeColumnInstance[T]).cell)
}
