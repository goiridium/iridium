package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type CustomPanelPage struct {
	page.BasePage
	PanelPageResolvable
}

func (cpp *CustomPanelPage) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return templ.NopComponent, nil
}

func (cpp *CustomPanelPage) RegisterRoutes(mux wrapper.IMux) {

}
