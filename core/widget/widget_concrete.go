package widget

type WidgetConcrete struct {
	Slug     string
	Name     string
	LazyLoad bool
	Hidden   bool
}

func NewConcreteWidget(slug string) *WidgetConcrete {
	return &WidgetConcrete{
		Slug: slug,
	}
}

// Getters
func (cw *WidgetConcrete) GetSlug() string {
	return cw.Slug
}

func (cw *WidgetConcrete) GetName() string {
	return cw.Name
}

func (cw *WidgetConcrete) IsLazyLoad() bool {
	return cw.LazyLoad
}

func (cw *WidgetConcrete) IsHidden() bool {
	return cw.Hidden
}

// Setters
func (cw *WidgetConcrete) SetName(name string) *WidgetConcrete {
	cw.Name = name
	return cw
}

func (cw *WidgetConcrete) SetLazyLoad(lazyLoad bool) *WidgetConcrete {
	cw.LazyLoad = lazyLoad
	return cw
}

func (cw *WidgetConcrete) SetHidden(hidden bool) *WidgetConcrete {
	cw.Hidden = hidden
	return cw
}
