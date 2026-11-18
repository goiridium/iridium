package tablewidget

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	iridiumContext "github.com/goiridium/iridium/core/context/ctxWidget"
	coreTable "github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/internal/registry"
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
	registry.RegisterContextFactory[*TableWidgetResolvable[T], *iridiumContext.Widget](
		resolvers.TableWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, _ *TableWidgetResolvable[T]) (*iridiumContext.Widget, error) {
			return iridiumContext.NewWidgetContext(r, w), nil
		},
	)

	// Resolve TableWidget -> TableWidgetInstance using the widget context
	registry.RegisterContextResolver[*TableWidgetResolvable[T], *TableWidgetInstance, *iridiumContext.Widget](
		resolvers.TableWidgetResolver,
		func(ctx *iridiumContext.Widget, v *TableWidgetResolvable[T]) (*TableWidgetInstance, error) {
			// Resolve table instance via registry (uses Column from table resolver factory)
			comp := registry.MustResolveConcreteWithRequest[*coreTable.TableResolvable[T], *coreTable.TableInstance, *ctxDriver.Column](
				ctx.Writer, ctx.Request,
				resolvers.TableResolverList, v.Table,
			)

			return &TableWidgetInstance{
				WidgetConcrete: v.WidgetResolvable.Resolve(ctx),
				Table:          comp,
			}, nil
		},
	)
}
