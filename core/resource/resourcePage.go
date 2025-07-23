package resource

import (
	"iridium/core/action"
	"iridium/core/field"
	"iridium/core/page"
)

type ResourcePage[T any] interface {
	page.Page
	GetFields() []field.Field
	GetHeaderActions() []*action.ConcreteAction[T]
	GetResource() Resource[T]
	SetResource(resource Resource[T]) *BaseResourcePage[T]
	SetFields(fields []field.Field) *BaseResourcePage[T]
}

type BaseResourcePage[T any] struct {
	page.BasePage
	Fields        []field.Field
	HeaderActions []*action.ConcreteAction[T]
	BaseResource  Resource[T]
}

func (p *BaseResourcePage[T]) GetFields() []field.Field {
	return p.Fields
}

func (p *BaseResourcePage[T]) GetHeaderActions() []*action.ConcreteAction[T] {
	return p.HeaderActions
}

func (p *BaseResourcePage[T]) GetResource() Resource[T] {
	return p.BaseResource
}

func (cp *BaseResourcePage[T]) SetResource(resource Resource[T]) *BaseResourcePage[T] {
	cp.BaseResource = resource
	return cp
}

func (p *BaseResourcePage[T]) SetFields(fields []field.Field) *BaseResourcePage[T] {
	p.Fields = fields
	return p
}
