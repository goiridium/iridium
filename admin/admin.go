package admin

import (
	"iridium/core"
	"net/http"
)

type AdminPanel struct {
	resources map[string]core.Resource
}

func NewAdminPanel() *AdminPanel {
	return &AdminPanel{
		resources: make(map[string]core.Resource),
	}
}

func (a *AdminPanel) Register(resource core.Resource) {
	a.resources[resource.GetSlug()] = resource
}

func (a *AdminPanel) SetupRoutes(mux *http.ServeMux) {
	// Register user resource
	userResource := resources.NewUserResource()
	a.Register(userResource)

	// Setup routes for each resource
	for slug, resource := range a.resources {
		// List page
		mux.HandleFunc("/admin/"+slug, a.handleList(resource))
		// Create page
		mux.HandleFunc("/admin/"+slug+"/create", a.handleCreate(resource))
		// Edit page
		mux.HandleFunc("/admin/"+slug+"/edit/", a.handleEdit(resource))
		// View page
		mux.HandleFunc("/admin/"+slug+"/view/", a.handleView(resource))
	}
}

func (a *AdminPanel) handleList(resource core.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := NewListPage(resource)
		page.Render(r.Context()).Render(r.Context(), w)
	}
}

func (a *AdminPanel) handleCreate(resource core.Resource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := NewCreatePage(resource)
		page.Render(r.Context()).Render(r.Context(), w)
	}
}
