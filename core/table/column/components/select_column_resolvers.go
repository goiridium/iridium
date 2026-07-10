package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
)

func RegisterSelectColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*SelectColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerSelectColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerSelectColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	bootstrap.RegisterContextResolver[*SelectColumnResolvable[T, SearchQuery, SortQuery], *SelectColumnConcrete[T, SearchQuery, SortQuery], *ctxDriver.Column](
		resolvers.SelectColumnResolver,
		func(ctx *ctxDriver.Column, value *SelectColumnResolvable[T, SearchQuery, SortQuery]) (*SelectColumnConcrete[T, SearchQuery, SortQuery], error) {
			return &SelectColumnConcrete[T, SearchQuery, SortQuery]{
				ColumnConcrete: *value.ColumnResolvable.Resolve(ctx),
				Resolvable:     value,
			}, nil
		},
	)

	bootstrap.RegisterContextResolver[*SelectColumnConcrete[T, SearchQuery, SortQuery], *SelectColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.SelectColumnResolver,
		func(ctx *ctxDriver.TableCell[T], value *SelectColumnConcrete[T, SearchQuery, SortQuery]) (*SelectColumnInstance[T], error) {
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
}
