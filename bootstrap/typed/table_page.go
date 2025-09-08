package typed

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/page/table"
	coreTable "github.com/asosick/iridium/core/table"
)

// ... existing code ...

func RegisterTablePageResolver[T any]() {
	// Build PanelPageContext from (w, r, v)
	bootstrap.RegisterContextFactory[*table.TablePage[T], *context.PanelPageContext](
		resolvers.TablePageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *table.TablePage[T]) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve TablePage[T] -> *TablePageInstance using the panel page context
	bootstrap.RegisterContextResolver[*table.TablePage[T], *table.TablePageInstance, *context.PanelPageContext](
		resolvers.TablePageResolver,
		func(panelCtx *context.PanelPageContext, v *table.TablePage[T]) (*table.TablePageInstance, error) {
			// Resolve table instance via registry (uses ColumnContext from its factory)
			tableInstance := bootstrap.MustResolveConcreteWithRequest[coreTable.TableResolvable[T], coreTable.TableInstance, *context.ColumnContext](
				panelCtx.Writer, panelCtx.Request,
				resolvers.TableResolverList, v.Table,
			)

			// Resolve the panel container
			panel := page2.PanelPageConcrete(v.PanelPageResolvable.Resolve(panelCtx))

			return &table.TablePageInstance{
				PanelPageConcrete: panel,
				Table:             tableInstance,
			}, nil
		},
	)
}
