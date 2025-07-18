package crud

import "iridium/core"

type EditPage[T any] struct {
	core.BaseResourcePage[T]
}

func NewEditPage[T any]() *EditPage[T] {
	return &EditPage[T]{
		BaseResourcePage: core.BaseResourcePage[T]{
			BasePage: core.BasePage{
				Name: "Edit",
				Slug: "edit",
			},
		},
	}
}
