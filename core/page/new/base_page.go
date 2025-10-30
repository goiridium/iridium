package new

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type IPage interface {
	GetName() string
	GetSlug() string
	Component(w http.ResponseWriter, r *http.Request) templ.Component
}

type IPagePanel interface {
	IPage
	RegisterRoutes(mux wrapper.IMux)
}

type IPageExternal interface {
	IPage
	RegisterRoutes(mux http.ServeMux)
}

type BasePage struct {
	Name string
	Slug string
}

func NewBasePage(name string, slug string) BasePage {
	return BasePage{
		Name: name,
		Slug: slug,
	}
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}

/*
We need to have a way to attach pages to panels and have customization options for those

We also need external pages. Those external pages can have forms, tables, whatever component you want.

I am thinking there is some nice way to nest these things.

I think we may need a hiearchy where we can get the component and register the routes to render that component
that can then ben overridien at each stage if required to wrap say forms inside panel pages.

*/
