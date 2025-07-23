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

//func NewCreatePage() *BaseCrudPage {
//	return &BaseCrudPage{
//		BasePage: BasePage{
//			name: "Create",
//			slug: "create",
//		},
//		pageType: enum.CreatePage,
//	}
//}
//
//func NewEditPage() *BaseCrudPage {
//	return &BaseCrudPage{
//		BasePage: BasePage{
//			name: "Edit",
//			slug: "edit",
//		},
//		pageType: enum.EditPage,
//	}
//}
//
//func NewViewPage() *BaseCrudPage {
//	return &BaseCrudPage{
//		BasePage: BasePage{
//			name: "View",
//			slug: "view",
//		},
//		pageType: enum.ViewPage,
//	}
//}
