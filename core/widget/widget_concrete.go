package widget

// WidgetConcrete is the part every resolved widget shares.
type WidgetConcrete struct {
	Slug          string
	LabelStr      string
	HiddenBool    bool
	ColumnSpanMap map[string]int
}

func NewWidgetConcrete(slug string) *WidgetConcrete {
	return &WidgetConcrete{
		Slug: slug,
	}
}

func (cw *WidgetConcrete) GetSlug() string {
	return cw.Slug
}

// GetLabel returns the widget's label (set with Label or LabelFn).
func (cw *WidgetConcrete) GetLabel() string {
	return cw.LabelStr
}

// IsHidden reports whether the widget is hidden for this request.
func (cw *WidgetConcrete) IsHidden() bool {
	return cw.HiddenBool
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
