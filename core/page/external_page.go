package page

import "github.com/asosick/iridium/network/wrapper"

type ExternalPage interface {
	Page
	RegisterRoutes(mux wrapper.Mux)
}

type BaseExternalPage struct {
	BasePage
}

func NewBaseExternalPage(name string, slug string) BaseExternalPage {
	return BaseExternalPage{
		BasePage: BasePage{
			Name: name,
			Slug: slug,
		},
	}
}
