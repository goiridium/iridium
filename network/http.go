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
	embeddedFS, err := fs.Sub(static.FS, "assets")
	if err != nil {
		panic("failed to init embedded static FS: " + err.Error())
	}
	fileSystem := http.FS(embeddedFS)

	// Optional: allow serving from disk during local development
	if os.Getenv("DEV_STATIC_FROM_DISK") == "1" {
		diskPath := "./static/assets"
		if _, err := os.Stat(diskPath); err == nil {
			fileSystem = http.Dir(diskPath)
		}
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
