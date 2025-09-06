package widget

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type WidgetResolvable struct {
	Slug     string
	Name     util.Resolvable[*context.WidgetContext, string]
	lazyLoad util.Resolvable[*context.WidgetContext, bool]
	hidden   util.Resolvable[*context.WidgetContext, bool]
}

func NewResolvableWidget(slug string) *WidgetResolvable {
	return &WidgetResolvable{
		Slug: slug,
	}
}

// Getters
func (rw *WidgetResolvable) GetSlug() string {
	return rw.Slug
}

func (rw *WidgetResolvable) GetName(ctx *context.WidgetContext) string {
	return rw.Name.Get(ctx)
}

func (rw *WidgetResolvable) IsLazyLoad(ctx *context.WidgetContext) bool {
	return rw.lazyLoad.Get(ctx)
}

func (rw *WidgetResolvable) IsHidden(ctx *context.WidgetContext) bool {
	return rw.hidden.Get(ctx)
}

// Setters
func (rw *WidgetResolvable) SetName(name any) *WidgetResolvable {
	util.SetFieldValue(&rw.Name, name)
	return rw
}

func (rw *WidgetResolvable) SetLazyLoad(lazyLoad any) *WidgetResolvable {
	util.SetFieldValue(&rw.lazyLoad, lazyLoad)
	return rw
}

func (rw *WidgetResolvable) SetHidden(hidden any) *WidgetResolvable {
	util.SetFieldValue(&rw.hidden, hidden)
	return rw
}

func (rw *WidgetResolvable) Resolve(ctx *context.WidgetContext) *WidgetConcrete {
	return &WidgetConcrete{
		Slug:     rw.Slug,
		Name:     rw.GetName(ctx),
		LazyLoad: rw.IsLazyLoad(ctx),
		Hidden:   rw.IsHidden(ctx),
	}
}
