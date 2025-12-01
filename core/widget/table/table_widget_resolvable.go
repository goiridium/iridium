package table

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TableWidgetResolvable[M core.Model] struct {
	// Todo - we may need additional resolution options for the table widget. May or may not... Leaving hardcoded to WidgetContext for now.
	widget.WidgetResolvable[*context.WidgetContext]
	Table table.TableResolvable[M]
}

func NewResolvableTableWidget[M core.Model](slug string) *TableWidgetResolvable[M] {
	return &TableWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget[*context.WidgetContext](slug),
		//Table:            *table.NewResolvableTable[M](slug, table.NewTable[M]()),
	}
}

func (rw *TableWidgetResolvable[M]) Resolve(ctx *context.WidgetContext) *widget.WidgetConcrete {
	return &widget.WidgetConcrete{
		Slug:     rw.Slug,
		Name:     rw.GetName(ctx),
		LazyLoad: rw.IsLazyLoad(ctx),
		Hidden:   rw.IsHidden(ctx),
	}
}

func (rw *TableWidgetResolvable[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithRequest[*TableWidgetResolvable[M], *TableWidgetInstance[M], *context.WidgetContext](
		w, r, resolvers.TableWidgetResolver, views.TableWidget, rw,
	)
}

func (rw *TableWidgetResolvable[M]) RegisterRoutes(mux wrapper.IMux) {

}
