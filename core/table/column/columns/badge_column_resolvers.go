package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

func RegisterBadgeColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*BadgeColumnResolvable[T]](func() {
		registerBadgeColumnResolvers[T]()
	})
}

func registerBadgeColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*BadgeColumnResolvable[T], *BadgeColumnConcrete[T], *ctxdriver.Column](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxdriver.Column, v *BadgeColumnResolvable[T]) (*BadgeColumnConcrete[T], error) {
			concrete := &BadgeColumnConcrete[T]{
				ColumnConcrete:            *v.ColumnResolvable.Resolve(ctx),
				BadgeColumnCellResolvable: v.BadgeColumnCellResolvable,
			}
			concrete.labels = resolveLabels(ctx, &v.ColumnResolvable, &v.OptionsMap)
			return concrete, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	registry.RegisterContextResolver[*BadgeColumnConcrete[T], *BadgeColumnInstance[T], *ctxdriver.TableCell[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *BadgeColumnConcrete[T]) (*BadgeColumnInstance[T], error) {
			instance := &BadgeColumnInstance[T]{ColumnInstance: *v.ColumnConcrete.Resolve(ctx)}
			if len(ctx.Values) > 1 {
				// Each badge has its item's own style.
				for _, item := range v.labels.Shown(ctx.Values) {
					instance.BadgesArr = append(instance.BadgesArr, CellBadge{
						ValueStr:                item,
						BadgeColumnCellConcrete: *v.BadgeColumnCellResolvable.Resolve(itemContext(ctx, item)),
					})
				}
			}
			if len(instance.BadgesArr) > 0 {
				instance.BadgeColumnCellConcrete = instance.BadgesArr[0].BadgeColumnCellConcrete
			} else {
				instance.BadgeColumnCellConcrete = *v.BadgeColumnCellResolvable.Resolve(ctx)
			}
			return instance, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*BadgeColumnCellResolvable[T], *BadgeColumnCellConcrete, *ctxdriver.TableCell[T]](
		resolvers.BadgeColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *BadgeColumnCellResolvable[T]) (*BadgeColumnCellConcrete, error) {
			return &BadgeColumnCellConcrete{
				Labels:         v.labels,
				PrefixIconObj:  v.PrefixIconObj.Get(ctx),
				PostfixIconObj: v.PostfixIconObj.Get(ctx),
				VariantStr:     v.VariantStr.Get(ctx),
				CustomColorStr: v.CustomColorStr.Get(ctx),
			}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(viewname.BadgeColumn, (*BadgeColumnInstance[T]).cell)
}
