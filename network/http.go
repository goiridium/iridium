package network

import (
	"context"
	"iridium/admin"
	"iridium/core"
	"iridium/view/layout"
	"net/http"
)

func SetupRoutes(a *admin.AdminPanel, mux *http.ServeMux) {
	// Register user resource
	// Setup routes for each resource
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		root := layout.Root(*a)
		root.Render(context.Background(), w)
	})

	for slug, resource := range a.GetResources() {
		// List page
		mux.HandleFunc("/admin/"+slug, handleList(resource))
		//// Create page
		//mux.HandleFunc("/admin/"+slug+"/create", a.handleCreate(resource))
		//// Edit page
		//mux.HandleFunc("/admin/"+slug+"/edit/", a.handleEdit(resource))
		//// View page
		mux.HandleFunc("/admin/"+slug+"/{id}", handleView(resource))

		for _, action := range resource.GetForm().GetHeaderActions() {
			mux.HandleFunc("/admin/"+slug+"/{id}/"+action.GetSlug(), func(writer http.ResponseWriter, request *http.Request) {
				action.ExecuteAction()
			})
		}
	}
}

func handleList(resource core.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		data := core.ListQuery(resource)

		page := layout.List(resource, resource.GetColumns(), data)
		err := page.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func handleView(resource core.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		id := r.PathValue("id")

		err := core.ViewQuery(resource, id)
		if err != nil {
			panic("FAILURE")
		}

		page := layout.View(resource, id)
		resource.GetForm()
		err = page.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}
