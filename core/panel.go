package core

import (
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/resource"
)

type Panel struct {
	resources map[string]resource.ResourceInterface
	pages     map[string]page.ResolvablePage
	slug      string
}

func NewPanel() *Panel {
	return &Panel{
		resources: make(map[string]resource.ResourceInterface),
		pages:     make(map[string]page.ResolvablePage),
		slug:      "admin",
	}
}

func (a *Panel) RegisterResource(resource resource.ResourceInterface) *Panel {
	a.resources[resource.GetSlug()] = resource
	return a
}

func (a *Panel) RegisterResources(resource ...resource.ResourceInterface) *Panel {
	for _, r := range resource {
		a.resources[r.GetSlug()] = r
	}
	return a
}

func (a *Panel) GetPages() map[string]page.ResolvablePage {
	return a.pages
}

func (a *Panel) RegisterPage(page page.ResolvablePage) *Panel {
	a.pages[page.GetSlug()] = page
	return a
}

func (a *Panel) GetResources() map[string]resource.ResourceInterface {
	return a.resources
}

func (a *Panel) GetSlug() string {
	return a.slug
}

func (a *Panel) SetSlug(slug string) *Panel {
	a.slug = slug
	return a
}
