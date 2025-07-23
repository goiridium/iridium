package crud

import (
	"iridium/core/page"
	"iridium/core/resource"
)

type ViewPage[T any] struct {
	resource.BaseResourcePage[T]
}

func NewViewPage[T any]() *ViewPage[T] {
	return &ViewPage[T]{
		BaseResourcePage: resource.BaseResourcePage[T]{
			BasePage: page.BasePage{
				Name: "View",
				Slug: "view",
			},
		},
	}
}
