package admin

import (
	"iridium/core"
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

func (a *AdminPanel) GetResources() map[string]core.Resource {
	return a.resources
}

//
//func (a *AdminPanel) handleCreate(resource core.Resource) http.HandlerFunc {
//	return func(w http.ResponseWriter, r *http.Request) {
//		page := NewCreatePage(resource)
//		page.Render(r.Context()).Render(r.Context(), w)
//	}
//}
