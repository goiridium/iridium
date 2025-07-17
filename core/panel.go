package core

type Panel struct {
	resources map[string]ResourceInterface
	slug      string
}

func NewPanel() *Panel {
	return &Panel{
		resources: make(map[string]ResourceInterface),
		slug:      "admin",
	}
}

func (a *Panel) RegisterResource(resource ResourceInterface) *Panel {
	a.resources[resource.GetSlug()] = resource
	return a
}

func (a *Panel) RegisterResources(resource ...ResourceInterface) *Panel {
	for _, r := range resource {
		a.resources[r.GetSlug()] = r
	}
	return a
}

func (a *Panel) GetResources() map[string]ResourceInterface {
	return a.resources
}

func (a *Panel) GetSlug() string {
	return a.slug
}

func (a *Panel) SetSlug(slug string) *Panel {
	a.slug = slug
	return a
}
