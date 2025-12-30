package table

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	coreTable "github.com/iridiumgo/iridium/core/table"
)

func RegisterTableWidgetResolvers[T core.Model]() {
	// TODO register the table widget. This is also going to require changes to the table itself to be able
	// to handle multiple tables on the same page. I believe the aplinejs code uses urls params and hence
	// does not support multiple tables on the same page.
	bootstrap.RegisterContextFactory[*TableWidgetResolvable[T], *iridiumContext.WidgetContext](
		resolvers.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ *TableWidgetResolvable[T]) (*iridiumContext.WidgetContext, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	bootstrap.RegisterContextResolver[*TableWidgetResolvable[T], *TableWidgetInstance[T], *iridiumContext.WidgetContext](
		resolvers.TableWidgetResolver,
		func(ctx *iridiumContext.WidgetContext, v *TableWidgetResolvable[T]) (*TableWidgetInstance[T], error) {
			// Resolve table instance via registry (uses ColumnContext from table resolver factory)
			comp := bootstrap.MustResolveConcreteWithRequest[*coreTable.TableResolvable[T], *coreTable.TableInstance[T], *ctxDriver.ColumnContext](
				ctx.Writer, ctx.Request,
				resolvers.TableResolverList, v.Table,
			)

			return &TableWidgetInstance[T]{
				WidgetConcrete: v.WidgetResolvable.Resolve(ctx),
				Table:          comp,
			}, nil
		},
	)
}
