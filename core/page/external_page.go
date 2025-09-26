package page

import "github.com/iridiumgo/iridium/network/wrapper"

type IExternalPage interface {
	IPage
	RegisterRoutes(mux wrapper.IMux)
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
