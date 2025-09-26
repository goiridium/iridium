package widget

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type WidgetResolvable[Context context.CustomContext] struct {
	Slug     string
	Name     util.Resolvable[Context, string]
	lazyLoad util.Resolvable[Context, bool]
	hidden   util.Resolvable[Context, bool]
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
func (rw *WidgetResolvable[Context]) SetName(name any) *WidgetResolvable[Context] {
	util.SetFieldValue(&rw.Name, name)
	return rw
}

func (rw *WidgetResolvable[Context]) SetLazyLoad(lazyLoad any) *WidgetResolvable[Context] {
	util.SetFieldValue(&rw.lazyLoad, lazyLoad)
	return rw
}

func (rw *WidgetResolvable[Context]) SetHidden(hidden any) *WidgetResolvable[Context] {
	util.SetFieldValue(&rw.hidden, hidden)
	return rw
}

func (rw *WidgetResolvable[Context]) Resolve(ctx Context) *WidgetConcrete {
	return bootstrap.MustResolveConcreteWithContext[*WidgetResolvable[Context], *WidgetConcrete, Context](
		ctx, resolvers.WidgetResolver, rw,
	)
}
