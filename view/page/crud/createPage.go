package crud

import (
	"iridium/core/page"
	"iridium/core/resource"
)

type CreatePage[T any] struct {
	resource.BaseResourcePage[T]
}

func NewCreatePage[T any]() *CreatePage[T] {
	return &CreatePage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "Create",
				Slug: "create",
			},
		},
	}
}
