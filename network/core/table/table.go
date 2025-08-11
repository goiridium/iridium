package table

import (
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/network/request"
	tableView "github.com/asosick/iridium/view/components/table"
	"net/http"
)

func handleTableRows[T any](t table.ResolvableTable[T]) http.HandlerFunc {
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

func handleTableData[T any](t table.ResolvableTable[T]) http.HandlerFunc {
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
