package concrete

type ConcreteWidget struct {
	Slug     string
	Name     string
	LazyLoad bool
	Hidden   bool
}

func NewConcreteWidget(slug string) *ConcreteWidget {
	return &ConcreteWidget{
		Slug: slug,
	}
}

// Getters
func (cw *ConcreteWidget) GetSlug() string {
	return cw.Slug
}

func (cw *ConcreteWidget) GetName() string {
	return cw.Name
}

func (cw *ConcreteWidget) IsLazyLoad() bool {
	return cw.LazyLoad
}

func (cw *ConcreteWidget) IsHidden() bool {
	return cw.Hidden
}

// Setters
func (cw *ConcreteWidget) SetName(name string) *ConcreteWidget {
	cw.Name = name
	return cw
}

func (cw *ConcreteWidget) SetLazyLoad(lazyLoad bool) *ConcreteWidget {
	cw.LazyLoad = lazyLoad
	return cw
}

func (cw *ConcreteWidget) SetHidden(hidden bool) *ConcreteWidget {
	cw.Hidden = hidden
	return cw
}
