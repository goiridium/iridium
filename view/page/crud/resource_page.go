package crud

import (
	"iridium/core/form"
	"iridium/core/page"
)

type BaseResourcePage[T any] struct {
	page.BasePage
	Form form.ConcreteForm[T]
}

func NewCreatePage[T any](form form.ConcreteForm[T]) *BaseResourcePage[T] {
	return &BaseResourcePage[T]{
		BasePage: page.BasePage{
			Name: "Create",
			Slug: "create",
		},
		Form: form,
	}
}

func NewEditPage[T any](form form.ConcreteForm[T]) *BaseResourcePage[T] {
	return &BaseResourcePage[T]{
		BasePage: page.BasePage{
			Name: "Edit",
			Slug: "edit",
		},
		Form: form,
	}
}

func NewViewPage[T any](form form.ConcreteForm[T]) *BaseResourcePage[T] {
	return &BaseResourcePage[T]{
		BasePage: page.BasePage{
			Name: "View",
			Slug: "view",
		},
		Form: form,
	}
}
