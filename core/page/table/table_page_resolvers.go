package table

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	page2 "github.com/iridiumgo/iridium/core/page/panel"
	coreTable "github.com/iridiumgo/iridium/core/table"
)

func RegisterTablePageResolver[T any]() {
	// Build PanelPageContext from (w, r, v)
	bootstrap.RegisterContextFactory[*TablePageResolvable[T], *context.PanelPageContext](
		resolvers.TablePageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *TablePageResolvable[T]) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve TablePageResolvable[T] -> *TablePageInstance using the panel page context
	bootstrap.RegisterContextResolver[*TablePageResolvable[T], *TablePageInstance[T], *context.PanelPageContext](
		resolvers.TablePageResolver,
		func(panelCtx *context.PanelPageContext, v *TablePageResolvable[T]) (*TablePageInstance[T], error) {
			// Resolve table instance via registry (uses ColumnContext from its factory)
			tableInstance := bootstrap.MustResolveConcreteWithRequest[coreTable.TableResolvable[T], coreTable.TableInstance[T], *context.ColumnContext](
				panelCtx.Writer, panelCtx.Request,
				resolvers.TableResolverList, v.Table,
			)

			// Resolve the panel container
			panel := page2.PanelPageConcrete(v.PanelPageResolvable.Resolve(panelCtx))

			return &TablePageInstance[T]{
				PanelPageConcrete: panel,
				Table:             tableInstance,
			}, nil
		},
	)
}
