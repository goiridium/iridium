package core

import "iridium/enum"

type Page interface {
	GetName() string
	GetSlug() string
}

type CrudPage interface {
	Page
	GetType() string
}

type BasePage struct {
	name string
	slug string
}

type BaseCrudPage struct {
	BasePage
	pageType enum.BaseCrudPageType
}

func NewPage(name string) *BasePage {
	return &BasePage{
		name: name,
	}
}

func (p *BasePage) GetName() string {
	return p.name
}

func (p *BasePage) GetSlug() string {
	return p.slug
}

func (p *BaseCrudPage) GetType() enum.BaseCrudPageType {
	return p.pageType
}

func NewCreatePage() *BaseCrudPage {
	return &BaseCrudPage{
		BasePage: BasePage{
			name: "Create",
			slug: "create",
		},
		pageType: enum.CreatePage,
	}
}

func NewEditPage() *BaseCrudPage {
	return &BaseCrudPage{
		BasePage: BasePage{
			name: "Edit",
			slug: "edit",
		},
		pageType: enum.EditPage,
	}
}

func NewViewPage() *BaseCrudPage {
	return &BaseCrudPage{
		BasePage: BasePage{
			name: "View",
			slug: "view",
		},
		pageType: enum.ViewPage,
	}
}
