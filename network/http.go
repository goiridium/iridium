package network

import (
	"context"
	"iridium/admin"
	"iridium/core"
	"iridium/core/driver/database"
	"iridium/network/request"
	"iridium/view/components/table"
	"iridium/view/layout"
	"net/http"
)

func GeneralRoutes(a *admin.AdminPanel, mux *http.ServeMux) {
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		root := layout.Root(*a)
		root.Render(context.Background(), w)
	})
}

func SetupRoutes[T any](resource core.Resource[T], mux *http.ServeMux) {
	// Register user resource
	// Setup routes for each resource

	// List page
	mux.HandleFunc("/admin/"+resource.GetSlug(), handleList(resource))
	mux.HandleFunc("/admin/"+resource.GetSlug()+"/table", handleTableData(resource))
	//// Create page
	//mux.HandleFunc("/admin/"+slug+"/create", a.handleCreate(resource))
	//// Edit page
	//mux.HandleFunc("/admin/"+slug+"/edit/", a.handleEdit(resource))
	//// View page
	mux.HandleFunc("/admin/"+resource.GetSlug()+"/{id}", handleView(resource))

	for _, action := range resource.GetForm().GetHeaderActions() {
		mux.HandleFunc("/admin/"+resource.GetSlug()+"/{id}/"+action.GetSlug(), action.HandleAuto(loadRecordFromRequest[T]))
	}

}
func loadRecordFromRequest[T any](r *http.Request) *T {
	var record T
	return &record
}

func handleTableData[T any](resource core.Resource[T]) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		requestData := request.NewTableRequest(r)
		data := database.ListQuery(resource, requestData)

		component := table.NewBaseTable[T](resource.GetSlug(), resource.GetTable().GetColumnList(), data).Component()
		err := component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func handleList[T any](resource core.Resource[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		requestData := request.NewTableRequest(r)
		data := database.ListQuery(resource, requestData)

		page := layout.List[T](resource, resource.GetTable().GetColumnList(), data)
		err := page.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func handleView[T any](resource core.Resource[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		id := r.PathValue("id")

		err := database.ViewQuery(resource, id)
		if err != nil {
			panic("FAILURE")
		}

		page := layout.View[T](resource, id)
		resource.GetForm()
		err = page.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}
