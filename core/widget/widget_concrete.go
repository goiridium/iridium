package widget

type WidgetConcrete struct {
	Slug          string
	Name          string
	LazyLoad      bool
	Hidden        bool
	ColumnSpanMap map[string]int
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

// GetColumnSpan returns how many columns of the page's widget grid this widget
// occupies, per breakpoint. Satisfies fieldUtil.HasColumnSpan.
func (cw *WidgetConcrete) GetColumnSpan() map[string]int {
	return cw.ColumnSpanMap
}

// SetColumnSpan sets the per-breakpoint column span (used by the page to
// constrain spans against its widget grid).
func (cw *WidgetConcrete) SetColumnSpan(span map[string]int) {
	cw.ColumnSpanMap = span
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
