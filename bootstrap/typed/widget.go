package typed

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	coreTable "github.com/asosick/iridium/core/table"
	table2 "github.com/asosick/iridium/core/widget/table"
)

// ... existing code ...

func RegisterWidgetResolvers[T any]() {
	// Build a WidgetContext from (w, r, v)
	bootstrap.RegisterContextFactory[table2.TableWidgetResolvable[T], *iridiumContext.WidgetContext](
		resolvers.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ table2.TableWidgetResolvable[T]) (*iridiumContext.WidgetContext, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	bootstrap.RegisterContextResolver[table2.TableWidgetResolvable[T], table2.TableWidgetInstance, *iridiumContext.WidgetContext](
		resolvers.TableWidgetResolver,
		func(ctx *iridiumContext.WidgetContext, v table2.TableWidgetResolvable[T]) (table2.TableWidgetInstance, error) {
			// Resolve table instance via registry (uses ColumnContext from table resolver factory)
			comp := bootstrap.MustResolveConcreteWithRequest[coreTable.TableResolvable[T], coreTable.TableInstance, *iridiumContext.ColumnContext](
				ctx.Writer, ctx.Request,
				resolvers.TableResolverList, v.Table,
			)

			return table2.TableWidgetInstance{
				ConcreteWidget: *v.Resolve(ctx),
				Table:          comp,
			}, nil
		},
	)
}
