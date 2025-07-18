package crud

import "iridium/core"

type ViewPage[T any] struct {
	core.BaseResourcePage[T]
}

func NewViewPage[T any]() *ViewPage[T] {
	return &ViewPage[T]{
		BaseResourcePage: core.BaseResourcePage[T]{
			BasePage: core.BasePage{
				Name: "View",
				Slug: "view",
			},
		},
	}
}
