package widget

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

type WidgetResolvable[Context context.CustomContext] struct {
	Slug     string
	Name     tools.Resolvable[Context, string]
	lazyLoad tools.Resolvable[Context, bool]
	hidden   tools.Resolvable[Context, bool]
}

func NewResolvableWidget[Context context.CustomContext](slug string) *WidgetResolvable[Context] {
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
	return rw.hidden.Get(ctx)
}

// Setters

// SetSlug replaces the widget's slug. Widget types that own additional route
// slugs (table, form) override this to keep those in sync.
func (rw *WidgetResolvable[Context]) SetSlug(slug string) {
	rw.Slug = slug
}

func (rw *WidgetResolvable[Context]) SetName(name any) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.Name, name)
	return rw
}

func (rw *WidgetResolvable[Context]) SetLazyLoad(lazyLoad any) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.lazyLoad, lazyLoad)
	return rw
}

func (rw *WidgetResolvable[Context]) SetHidden(hidden any) *WidgetResolvable[Context] {
	tools.SetFieldValue(&rw.hidden, hidden)
	return rw
}

func (rw *WidgetResolvable[Context]) Resolve(ctx Context) *WidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*WidgetResolvable[Context], *WidgetConcrete, Context](
		ctx, resolvers.WidgetResolver, rw,
	)
}
