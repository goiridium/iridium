package table

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	iridiumContext "github.com/iridiumgo/iridium/core/context/ctxWidget"
	coreTable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterTableWidgetResolvers[T core.Model]() {
	widget.RegisterWidgetResolversWithContext[*iridiumContext.Widget]()
	registerTableWidgetResolverOnce[*TableWidgetResolvable[T]](func() {
		registerTableWidgetResolver[T]()
	})
}

func registerTableWidgetResolver[T core.Model]() {
	// TODO register the table widget. This is also going to require changes to the table itself to be able
	// to handle multiple tables on the same page. I believe the aplinejs code uses urls params and hence
	// does not support multiple tables on the same page.
	bootstrap.RegisterContextFactory[*TableWidgetResolvable[T], *iridiumContext.Widget](
		resolvers.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ *TableWidgetResolvable[T]) (*iridiumContext.Widget, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	bootstrap.RegisterContextResolver[*TableWidgetResolvable[T], *TableWidgetInstance[T], *iridiumContext.Widget](
		resolvers.TableWidgetResolver,
		func(ctx *iridiumContext.Widget, v *TableWidgetResolvable[T]) (*TableWidgetInstance[T], error) {
			// Resolve table instance via registry (uses Column from table resolver factory)
			comp := bootstrap.MustResolveConcreteWithRequest[*coreTable.TableResolvable[T], *coreTable.TableInstance[T], *ctxDriver.Column](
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
