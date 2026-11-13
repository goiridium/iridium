package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterSelectColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*SelectColumnResolvable[T]](func() {
		registerSelectColumnResolvers[T]()
	})
}

func registerSelectColumnResolvers[T core.Model]() {
	registry.RegisterContextResolver[*SelectColumnResolvable[T], *SelectColumnConcrete[T], *ctxDriver.Column](
		resolvers.SelectColumnResolver,
		func(ctx *ctxDriver.Column, value *SelectColumnResolvable[T]) (*SelectColumnConcrete[T], error) {
			return &SelectColumnConcrete[T]{
				ColumnConcrete: *value.ColumnResolvable.Resolve(ctx),
				Resolvable:     value,
			}, nil
		},
	)

	registry.RegisterContextResolver[*SelectColumnConcrete[T], *SelectColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.SelectColumnResolver,
		func(ctx *ctxDriver.TableCell[T], value *SelectColumnConcrete[T]) (*SelectColumnInstance[T], error) {
			base := value.ColumnConcrete.Resolve(ctx)
			modelDriver, _ := ctx.Driver.(driver.IDriver[T])
			fieldCtx := newInlineSelectFieldContext(ctx.Request, ctx.Writer, ctx.Model, modelDriver, value.GetKey(), []string{ctx.Value}, false)
			return &SelectColumnInstance[T]{
				ColumnInstance: *base,
				Select: value.Resolvable.resolveField(
					fieldCtx, ctx.Model, []string{ctx.Value}, core.GetID(ctx.Model),
					ctx.TableFEID, ctx.TableInlineUpdateRoute, true, ctx.TableRequest,
				),
			}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(views.SelectColumn, (*SelectColumnInstance[T]).cell)
}
