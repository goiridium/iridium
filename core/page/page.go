package page

import (
	"github.com/a-h/templ"
)

type Page interface {
	GetName() string
	GetSlug() string
	Component() templ.Component
}

type BasePage struct {
	Name string
	Slug string
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}
