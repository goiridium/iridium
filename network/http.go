package network

import (
	"context"
	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/static"
	"github.com/asosick/iridium/view/layout"
	page2 "github.com/asosick/iridium/view/pages"
	"io/fs"
	"net/http"
	"os"
)

func GeneralRoutes(mux *http.ServeMux) {
	var fileSystem http.FileSystem

	if os.Getenv("PROD_MODE") == "true" {
		// Production: serve from embedded FS
		fsys, _ := fs.Sub(static.FS, "static/assets")
		fileSystem = http.FS(fsys)
	} else {
		// Development: serve from disk for live reload
		fileSystem = http.Dir("./static/assets")
	}

	mux.Handle("/static/assets/", http.StripPrefix("/static/assets/", http.FileServer(fileSystem)))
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
