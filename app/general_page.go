package app

import (
	"github.com/asosick/iridium-icons/icon/icons"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/network/wrapper"

	"net/http"
)

type GeneralPage struct {
	page.ResolvablePanelPage
}

func NewGeneralPage() *GeneralPage {
	return &GeneralPage{
		ResolvablePanelPage: *page.NewBasePanelPage("General Page", "/general-page", icons.Notebook),
	}
}

func (gp *GeneralPage) RegisterRoutes(mux wrapper.Mux) {
	// for _, w := range gp.HeaderWidgetsArr {
	//	w.RegisterRoutes(mux)
	// }

	mux.HandleFunc(
		gp.GetSlug(), func(writer http.ResponseWriter, request *http.Request) {
			GeneralPageComponent().Render(request.Context(), writer)
		},
	)
}

// func GeneralPage() page.Page {
//	p := page.ComponentPage{
//		BasePage: page.BasePage{
//			NameStr: "General Page",
//			Slug: "/general-page",
//			IconObj: "notepad-text",
//		},
//	}
//	p.SetComponent(GeneralPageComponent())
//	return &p
// }
