package network

import (
	"context"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/layout"
	page2 "github.com/asosick/iridium/view/pages"
	"net/http"
)

func GeneralRoutes(mux *http.ServeMux) {
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
}

func DashboardRoute(p *panel.Panel, mux wrapper.Mux) {
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		root := layout.AppRoot(p, page2.Dashboard())
		root.Render(context.Background(), w)
	})
}
