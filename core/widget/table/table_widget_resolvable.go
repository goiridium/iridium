package table

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TableWidgetResolvable[M core.Model] struct {
	// Todo - we may need additional resolution options for the table widget. May or may not... Leaving hardcoded to Widget for now.
	widget.WidgetResolvable[*ctxWidget.Widget]
	Table *table.TableResolvable[M]
}

func (rw *TableWidgetResolvable[M]) Resolve(ctx *ctxWidget.Widget) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*TableWidgetResolvable[M], *TableWidgetInstance[M], *ctxWidget.Widget](
		ctx, resolvers.TableWidgetResolver, rw,
	)
}

func (rw *TableWidgetResolvable[M]) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*TableWidgetResolvable[M], *TableWidgetInstance[M], *ctxWidget.Widget](
		w, r, resolvers.TableWidgetResolver, rw,
	)
}

func NewResolvableTableWidget[M core.Model](slug string, definition *table.TableDefinition[M]) *TableWidgetResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &TableWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget[*ctxWidget.Widget](slug),
		Table:            table.NewResolvableTable[M](slug, definition),
	}
}

func (rw *TableWidgetResolvable[M]) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithRequest[*TableWidgetResolvable[M], *TableWidgetInstance[M], *ctxWidget.Widget](
		w, r, resolvers.TableWidgetResolver, views.TableWidget, rw,
	)
}

func (rw *TableWidgetResolvable[M]) RegisterRoutes(mux wrapper.IMux) {
	table.RegisterRoutes[M](rw.Table, mux)
}

// SetSlug keeps the widget slug and the underlying table's route slugs in sync
// so the registered routes and the rendered client base path match.
func (rw *TableWidgetResolvable[M]) SetSlug(slug string) {
	rw.WidgetResolvable.Slug = slug
	rw.Table.SetSlug(slug)
}
