package core

import (
	"github.com/a-h/templ"
)

type Page interface {
	GetName() string
	GetSlug() string
	Component() templ.Component
}

type ResourcePage[T any] interface {
	Page
	GetFields() []Field
	GetHeaderActions() []*CoreAction[T]
	GetResource() Resource[T]
	SetResource(resource Resource[T]) *BaseResourcePage[T]
	SetFields(fields []Field) *BaseResourcePage[T]
}

type BasePage struct {
	Name string
	Slug string
}

type BaseResourcePage[T any] struct {
	BasePage
	Fields        []Field
	HeaderActions []*CoreAction[T]
	BaseResource  Resource[T]
}

func (p *BasePage) GetName() string {
	return p.Name
}

func (p *BasePage) GetSlug() string {
	return p.Slug
}

func (p *BaseResourcePage[T]) GetFields() []Field {
	return p.Fields
}

func (p *BaseResourcePage[T]) GetHeaderActions() []*CoreAction[T] {
	return p.HeaderActions
}

func (p *BaseResourcePage[T]) GetResource() Resource[T] {
	return p.BaseResource
}

func (cp *BaseResourcePage[T]) SetResource(resource Resource[T]) *BaseResourcePage[T] {
	cp.BaseResource = resource
	return cp
}

func (p *BaseResourcePage[T]) SetFields(fields []Field) *BaseResourcePage[T] {
	p.Fields = fields
	return p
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
