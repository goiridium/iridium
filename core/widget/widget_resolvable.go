package widget

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/tools"
)

type WidgetResolvable[Context context.CustomContext] struct {
	Slug          string
	Name          tools.Resolvable[Context, string]
	lazyLoad      tools.Resolvable[Context, bool]
	Hidden        tools.Resolvable[Context, bool]
	ColumnSpanMap tools.Resolvable[Context, map[string]int]
}

func NewWidgetResolvable[Context context.CustomContext](slug string) *WidgetResolvable[Context] {
	RegisterWidgetResolversWithContext[Context]()
	return &WidgetResolvable[Context]{
		Slug: slug,
	}
}

// Getters
func (rw *WidgetResolvable[Context]) GetSlug() string {
	return rw.Slug
}

func (rw *WidgetResolvable[Context]) GetName(ctx Context) string {
	return rw.Name.Get(ctx)
}

func (rw *WidgetResolvable[Context]) IsLazyLoad(ctx Context) bool {
	return rw.lazyLoad.Get(ctx)
}

func (rw *WidgetResolvable[Context]) IsHidden(ctx Context) bool {
	return rw.Hidden.Get(ctx)
}

// GetColumnSpan resolves the per-breakpoint column span for the widget.
func (rw *WidgetResolvable[Context]) GetColumnSpan(ctx Context) map[string]int {
	return rw.ColumnSpanMap.Get(ctx)
}

// Setters

// SetSlug replaces the widget's slug. Widget types that own additional route
// slugs (table, form) override this to keep those in sync.
func (rw *WidgetResolvable[Context]) SetSlug(slug string) {
	rw.Slug = slug
}

func (rw *WidgetResolvable[Context]) SetName(name string) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, name)
	return rw
}

// SetNameFn resolves the widget's display name per request.
func (rw *WidgetResolvable[Context]) SetNameFn(fn func(ctx Context) string) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, fn)
	return rw
}

func (rw *WidgetResolvable[Context]) SetLazyLoad(lazyLoad bool) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.lazyLoad, lazyLoad)
	return rw
}

// SetLazyLoadFn resolves the widget's lazy-load flag per request.
func (rw *WidgetResolvable[Context]) SetLazyLoadFn(fn func(ctx Context) bool) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.lazyLoad, fn)
	return rw
}

func (rw *WidgetResolvable[Context]) SetHidden(hidden bool) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Hidden, hidden)
	return rw
}

// SetHiddenFn resolves the widget's hidden flag per request.
func (rw *WidgetResolvable[Context]) SetHiddenFn(fn func(ctx Context) bool) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Hidden, fn)
	return rw
}

// Span sets a per-breakpoint number of grid columns this widget occupies within
// the page's widget grid (set via the page's HeaderColumns/FooterColumns). Keys
// are breakpoint names ("xs", "sm", "md", "lg", "xl", "2xl"). Mirrors a form
// field's ColumnSpan.
func (rw *WidgetResolvable[Context]) Span(span map[string]int) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.ColumnSpanMap, span)
	return rw
}

// SpanFixed is shorthand for the same span at every breakpoint.
func (rw *WidgetResolvable[Context]) SpanFixed(span int) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.ColumnSpanMap, fieldUtil.ColumnSpanFixed(span))
	return rw
}

// SpanFull makes the widget span the full width of the page's widget grid.
func (rw *WidgetResolvable[Context]) SpanFull() *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.ColumnSpanMap, map[string]int{})
	return rw
}

func (rw *WidgetResolvable[Context]) Resolve(ctx Context) *WidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*WidgetResolvable[Context], *WidgetConcrete, Context](
		ctx, resolvers.WidgetResolver, rw,
	)
}
