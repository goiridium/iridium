package widget

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"

	"github.com/iridiumgo/iridium/network/wrapper"
)

type IWidgetConcrete interface {
	GetSlug() string
	Component() templ.Component
}

// Todo - during widget refactory, this needs to be adjust to any context not just widget context.
type IWidgetResolvable interface {
	GetSlug() string
	// SetSlug replaces the widget's slug (and any underlying route slugs).
	// Pages use this to nest a widget's routes under the page's own slug so
	// the registered route and the rendered client URL stay in sync.
	SetSlug(slug string)
	RegisterRoutes(wrapper.IMux)
	Resolve(ctx *ctxWidget.Widget) IWidgetConcrete
	ResolveViaRequest(r *http.Request, w http.ResponseWriter) IWidgetConcrete
	Component(w http.ResponseWriter, r *http.Request) templ.Component
}

type BaseWidget struct {
	Slug     string
	Name     string
	LazyLoad bool
}

func (bw *BaseWidget) GetName() string {
	return bw.Name
}

func (bw *BaseWidget) GetSlug() string {
	return bw.Slug
}

// Setters

func (bw *BaseWidget) SetSlug(slug string) *BaseWidget {
	bw.Slug = slug
	return bw
}

func (bw *BaseWidget) SetName(name string) *BaseWidget {
	bw.Name = name
	return bw
}

func (bw *BaseWidget) SetLazyLoad(lazyLoad bool) *BaseWidget {
	bw.LazyLoad = lazyLoad
	return bw
}
