package resource

import (
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/network/request"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/components/table"
	"net/http"
)

func (r *BaseResource[T]) RegisterRoutes(mux *wrapper.PanelMux) {
	mux.HandleFunc(r.GetSlug(), r.handleList())
	mux.HandleFunc(r.GetSlug()+"/table", r.handleTableData())
	mux.HandleFunc(r.GetSlug()+"/table/row", r.handleTableRows())

	for _, action := range r.GetTable().Actions {
		route := action.GetSlug()
		mux.HandleFunc(route, action.HandleRegisterFunc)
	}

	for _, action := range r.GetHeaderActions() {
		route := action.GetSlug()
		mux.HandleFunc(route, action.HandleRegisterFunc)
	}

	for _, page := range r.GetPages() {
		page.RegisterRoutes(mux)
	}
}

func (r *BaseResource[T]) handleTableRows() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		t := r.GetTable()
		ctx := iridiumContext.NewColumnContext(req, w, request.NewTableRequest(req))
		data, err := r.GetDriver().ListQuery(t, ctx)

		component := table.TableRow(t.Resolve(ctx), *data)
		err = component.Render(req.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func (r *BaseResource[T]) handleTableData() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		//
		//t := r.GetTable()
		//ctx := iridiumContext.NewColumnContext(req, w, request.NewTableRequest(r))
		//data, err := r.GetDriver().ListQuery(t, ctx)
		//
		//component := table.TableContent[T](t.Resolve(ctx), *data)
		//err = component.Render(req.Context(), w)
		//if err != nil {
		//	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		//	return
		//}
	}
}

func (r *BaseResource[T]) handleList() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		//t := r.GetTable()
		//ctx := iridiumContext.NewColumnContext(req, w, request.NewTableRequest(r))
		//
		//// Use the driver instead of direct database access
		//data, err := r.GetDriver().ListQuery(t, ctx)
		//if err != nil {
		//	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		//	return
		//}
		//
		////baseTable := table.NewBaseTable[T](resource, t.Resolve(ctx), *data)
		//component := layout.List[T](r.GetName(), t.Resolve(ctx), *data, r.ResolveActions(w, r))
		//err = component.Render(req.Context(), w)
		//if err != nil {
		//	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		//	return
		//}
	}

}
