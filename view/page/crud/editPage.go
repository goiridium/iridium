package crud

import (
	"iridium/core/page"
	"iridium/core/resource"
)

type EditPage[T any] struct {
	resource.BaseResourcePage[T]
}

func NewEditPage[T any]() *EditPage[T] {
	return &EditPage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "Edit",
				Slug: "edit",
			},
		},
	}
}
