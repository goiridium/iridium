package table

import (
	"github.com/a-h/templ"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/request"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/presenter"
	"github.com/asosick/iridium/presenter/defaults"
	tableView "github.com/asosick/iridium/view/components/table"
	"net/http"
)

func HandleTableRows[T any](t table.ResolvableTable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))
		data, err := t.GetDriver().ListQuery(*t.ResolveColumns(ctx), *t.Filters, ctx)

		component := tableView.TableRow(t.Resolve(ctx), *data)
		err = component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// Getting close. Fic this bugs and push the resoltuon. Table route shhow be handled separately than view.
// Make the view page actually handle the `list call, by place that where it loads the table and the surrounding shit in that page itself, not next to the other routes!

func HandleTableData[T any](t table.ResolvableTable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))
		data, err := t.GetDriver().ListQuery(*t.ResolveColumns(ctx), *t.Filters, ctx)

		component := tableView.TableContent(t.Resolve(ctx), *data)
		err = component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func HandleTable[T any](t table.ResolvableTable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		comp, err := presenter.PresentHTTPNamed[table.ResolvableTable[T]](w, r, defaults.TableResolverList, defaults.TableViewBase, t)

		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func Component[T any](t table.ResolvableTable[T], w http.ResponseWriter, r *http.Request) templ.Component {
	ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))

	// Use the driver instead of direct database access
	resolvedTable := t.Resolve(ctx)

	data, err := t.GetDriver().ListQuery(*resolvedTable.Columns, *resolvedTable.Filters, ctx)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return templ.NopComponent
	}

	return tableView.NewBaseTable(resolvedTable, *data).Component()
}

func RegisterRoutes[T any](t table.ResolvableTable[T], mux wrapper.Mux) {
	mux.Handle(t.Slug+"/table", HandleTable(t))
	mux.Handle(t.Slug+"/table/data", HandleTableData(t))
	mux.Handle(t.Slug+"/table/row", HandleTableRows(t))
}
