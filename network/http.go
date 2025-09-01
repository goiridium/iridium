package network

import (
	"context"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/asosick/iridium/core/panel"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/layout"
	page2 "github.com/asosick/iridium/view/pages"
)

func GeneralRoutes(mux *http.ServeMux) {
	// embeddedFS, err := fs.Sub(static.FS, "assets")
	// if err != nil {
	// 	panic("failed to init embedded static FS: " + err.Error())
	// }
	var fileSystem http.FileSystem
	// fileSystem = http.FS(embeddedFS)

	// Optional: serve from disk during development
	// if os.Getenv("DEV_STATIC_FROM_DISK") == "1" {
	diskPath := "./static/assets"
	if _, err := os.Stat(diskPath); err == nil {
		fileSystem = http.Dir(diskPath)
	}
	// }

	mux.Handle(
		"/static/assets/", http.StripPrefix(
			"/static/assets/",
			http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					path := r.URL.Path

					// Prefer Brotli if supported
					if strings.Contains(r.Header.Get("Accept-Encoding"), "br") {
						brPath := path + ".br"
						if f, err := fileSystem.Open(brPath); err == nil {
							defer f.Close()
							w.Header().Set("Content-Encoding", "br")
							w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
							http.ServeContent(w, r, path, time.Now(), f)
							return
						}
					}

					// Fall back to gzip
					if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
						gzPath := path + ".gz"
						if f, err := fileSystem.Open(gzPath); err == nil {
							defer f.Close()
							w.Header().Set("Content-Encoding", "gzip")
							w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
							http.ServeContent(w, r, path, time.Now(), f)
							return
						}
					}

					// Default: serve uncompressed
					http.FileServer(fileSystem).ServeHTTP(w, r)
				},
			),
		),
	)
}

func DashboardRoute(p *panel.Panel, mux wrapper.Mux) {
	mux.HandleFunc(
		"/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			root := layout.AppRoot(p, page2.Dashboard())
			root.Render(context.Background(), w)
		},
	)
}
