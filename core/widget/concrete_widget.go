package widget

type ConcreteWidget struct {
	slug     string
	name     string
	lazyLoad bool
	hidden   bool
}

func NewConcreteWidget(slug string) *ConcreteWidget {
	return &ConcreteWidget{
		slug: slug,
	}
}

// Getters
func (cw *ConcreteWidget) GetSlug() string {
	return cw.slug
}

func (cw *ConcreteWidget) GetName() string {
	return cw.name
}

func (cw *ConcreteWidget) IsLazyLoad() bool {
	return cw.lazyLoad
}

func (cw *ConcreteWidget) IsHidden() bool {
	return cw.hidden
}

// Setters
func (cw *ConcreteWidget) SetName(name string) *ConcreteWidget {
	cw.name = name
	return cw
}

func (cw *ConcreteWidget) SetLazyLoad(lazyLoad bool) *ConcreteWidget {
	cw.lazyLoad = lazyLoad
	return cw
}

func (cw *ConcreteWidget) SetHidden(hidden bool) *ConcreteWidget {
	cw.hidden = hidden
	return cw
}
