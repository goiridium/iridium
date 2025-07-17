package crud

import (
	"iridium/core"
)

type CreatePage[T any] struct {
	core.BaseResourcePage[T]
}

func NewCreatePage[T any]() *CreatePage[T] {
	return &CreatePage[T]{
		BaseResourcePage: core.BaseResourcePage[T]{
			BasePage: core.BasePage{
				Name: "Create",
				Slug: "create",
			},
		},
	}
}
