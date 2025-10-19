package _app

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"

	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/network/wrapper"

	"net/http"
)

type GeneralPage struct {
	panel.PanelPageResolvable
}

func NewGeneralPage() *GeneralPage {
	return &GeneralPage{
		PanelPageResolvable: *panel.NewBasePanelPage("General IPage", "/general-page", icons.Notebook),
	}
}

func (gp *GeneralPage) RegisterRoutes(mux wrapper.IMux) {
	// for _, w := range gp.HeaderWidgetsArr {
	//	w.RegisterRoutes(mux)
	// }

	mux.HandleFunc(
		gp.GetSlug(), func(writer http.ResponseWriter, request *http.Request) {
			GeneralPageComponent().Render(request.Context(), writer)
		},
	)
}

// func GeneralPage() page.IPage {
//	p := page.ComponentPage{
//		BasePage: page.BasePage{
//			NameStr: "General IPage",
//			Slug: "/general-page",
//			IconObj: "notepad-text",
//		},
//	}
//	p.SetComponent(GeneralPageComponent())
//	return &p
// }
