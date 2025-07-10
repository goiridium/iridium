package admin

import (
	"iridium/core"
)

type AdminPanel struct {
	resources map[string]core.ResourceInterface
}

func NewAdminPanel() *AdminPanel {
	return &AdminPanel{
		resources: make(map[string]core.ResourceInterface),
	}
}

func (a *AdminPanel) Register(resource core.ResourceInterface) {
	a.resources[resource.GetSlug()] = resource
}

func (a *AdminPanel) GetResources() map[string]core.ResourceInterface {
	return a.resources
}
