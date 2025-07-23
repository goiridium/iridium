package crud

import (
	"iridium/core/form"
	"iridium/core/page"
	"iridium/core/resource"
)

type ResourcePage[T any] struct {
	resource.BaseResourcePage[T]
}

func NewCreatePage[T any](form form.CoreForm[T]) *ResourcePage[T] {
	return &ResourcePage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "Create",
				Slug: "create",
			},
			Form: form,
		},
	}
}

func NewEditPage[T any](form form.CoreForm[T]) *ResourcePage[T] {
	return &ResourcePage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "Edit",
				Slug: "edit",
			},
			Form: form,
		},
	}
}

func NewViewPage[T any](form form.CoreForm[T]) *ResourcePage[T] {
	return &ResourcePage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "View",
				Slug: "view",
			},
			Form: form,
		},
	}
}
