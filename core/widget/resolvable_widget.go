package widget

import (
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/widgets"
	"net/http"
)

type ResolvableWidget struct {
	slug     string
	name     util.Resolvable[context.WidgetContext, string]
	lazyLoad util.Resolvable[context.WidgetContext, bool]
	hidden   util.Resolvable[context.WidgetContext, bool]
}

func NewResolvableWidget(slug string) *ResolvableWidget {
	return &ResolvableWidget{
		slug: slug,
	}
}

// Getters
func (rw *ResolvableWidget) GetSlug() string {
	return rw.slug
}

func (rw *ResolvableWidget) GetName(ctx *context.WidgetContext) string {
	return rw.name.Get(ctx)
}

func (rw *ResolvableWidget) IsLazyLoad(ctx *context.WidgetContext) bool {
	return rw.lazyLoad.Get(ctx)
}

func (rw *ResolvableWidget) IsHidden(ctx *context.WidgetContext) bool {
	return rw.hidden.Get(ctx)
}

// Setters
func (rw *ResolvableWidget) SetName(name any) *ResolvableWidget {
	util.SetFieldValue(&rw.name, name)
	return rw
}

func (rw *ResolvableWidget) SetLazyLoad(lazyLoad any) *ResolvableWidget {
	util.SetFieldValue(&rw.lazyLoad, lazyLoad)
	return rw
}

func (rw *ResolvableWidget) SetHidden(hidden any) *ResolvableWidget {
	util.SetFieldValue(&rw.hidden, hidden)
	return rw
}

func (rw *ResolvableWidget) Resolve(ctx *context.WidgetContext) *ConcreteWidget {
	return &ConcreteWidget{
		slug:     rw.slug,
		name:     rw.GetName(ctx),
		lazyLoad: rw.IsLazyLoad(ctx),
		hidden:   rw.IsHidden(ctx),
	}
}
