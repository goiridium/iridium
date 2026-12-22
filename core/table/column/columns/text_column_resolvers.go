package columns

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterTextColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*TextColumnResolvable[T]](func() {
		registerTextColumnResolvers[T]()
	})
}

func registerTextColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*TextColumnResolvable[T], *TextColumnConcrete[T], *ctxdriver.Column](
		resolvers.TextColumnResolver,
		func(ctx *ctxdriver.Column, v *TextColumnResolvable[T]) (*TextColumnConcrete[T], error) {
			concrete := &TextColumnConcrete[T]{
				ColumnConcrete:           *v.ColumnResolvable.Resolve(ctx),
				TextColumnCellResolvable: v.TextColumnCellResolvable,
			}
			concrete.format.BoolBool = v.StateCallbackFn == nil && fieldutil.HoldsBool(reflect.TypeFor[T](), v.Key)
			return concrete, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	registry.RegisterContextResolver[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxdriver.TableCell[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *TextColumnConcrete[T]) (*TextColumnInstance[T], error) {
			return &TextColumnInstance[T]{
				ColumnInstance:         *v.ColumnConcrete.Resolve(ctx),
				TextColumnCellConcrete: *v.TextColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxdriver.TableCell[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *TextColumnCellResolvable[T]) (*TextColumnCellConcrete, error) {
			return &TextColumnCellConcrete{Format: v.format}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(views.TextColumn, (*TextColumnInstance[T]).cell)
}
