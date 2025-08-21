package widget

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type Widget interface {
	GetSlug() string
	RegisterRoutes(wrapper.Mux)
	//Resolve(ctx *context.WidgetContext) *concrete.ConcreteWidget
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
