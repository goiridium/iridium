package table

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	networkTable "github.com/iridiumgo/iridium/network/core/table"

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
	Table *table.TableResolvable[M]
}

func (rw *TableWidgetResolvable[M]) Resolve(ctx *context.WidgetContext) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TableWidgetResolvable[M], *TableWidgetInstance[M], *context.WidgetContext](
		ctx, resolvers.TableWidgetResolver, rw,
	)
}

func (rw *TableWidgetResolvable[M]) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*TableWidgetResolvable[M], *TableWidgetInstance[M], *context.WidgetContext](
		w, r, resolvers.TableWidgetResolver, rw,
	)
}

func NewResolvableTableWidget[M core.Model](slug string, definition *table.TableDefinition[M]) *TableWidgetResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &TableWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget[*context.WidgetContext](slug),
		Table:            table.NewResolvableTable[M](slug, definition),
	}
}

func (rw *TableWidgetResolvable[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithRequest[*TableWidgetResolvable[M], *TableWidgetInstance[M], *context.WidgetContext](
		w, r, resolvers.TableWidgetResolver, views.TableWidget, rw,
	)
}

func (rw *TableWidgetResolvable[M]) RegisterRoutes(mux wrapper.IMux) {
	networkTable.RegisterRoutes[M](rw.Table, mux)
}
