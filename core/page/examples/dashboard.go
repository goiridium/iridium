package examples

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page/panel"
)

type Dashboard struct {
	panel.CustomPanelPage
}

func NewDashboard() *Dashboard {
	return &Dashboard{
		CustomPanelPage: *panel.NewCustomPanelPage("dashboard", "/"),
	}
}

func (d *Dashboard) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return d.CustomPanelPage.GetComponent(w, r)
}
