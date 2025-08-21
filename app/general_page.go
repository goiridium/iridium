package app

import (
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type GeneralPage struct {
	page.BasePanelPage
}

func NewGeneralPage() *GeneralPage {
	return &GeneralPage{
		BasePanelPage: *page.NewBasePanelPage("General Page", "/general-page", "notepad-text").
			SetWidgets(
			//widget.NewChart(),
			),
	}
}

func (gp *GeneralPage) RegisterRoutes(mux wrapper.Mux) {
	//for _, w := range gp.HeaderWidgets {
	//	w.RegisterRoutes(mux)
	//}

	mux.HandleFunc(gp.GetSlug(), func(writer http.ResponseWriter, request *http.Request) {
		GeneralPageComponent().Render(request.Context(), writer)
	})
}

//func GeneralPage() page.Page {
//	p := page.ComponentPage{
//		BasePage: page.BasePage{
//			Name: "General Page",
//			Slug: "/general-page",
//			Icon: "notepad-text",
//		},
//	}
//	p.SetComponent(GeneralPageComponent())
//	return &p
//}
