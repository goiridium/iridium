package page

import (
	"github.com/a-h/templ"
	"net/http"
)

type Page interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	Component() templ.Component
}

type ResolvablePage interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	Component(writer http.ResponseWriter, req *http.Request) templ.Component
}

type BasePage struct {
	Name string
	Slug string
	Icon string
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}

func (p *BasePage) GetIcon() string { return p.Icon }
