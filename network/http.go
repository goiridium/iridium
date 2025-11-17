package network

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/static"
)

func GeneralRoutes(mux *http.ServeMux) {
	var fileSystem http.FileSystem

	// Try embedded FS first (for production/library usage)
	embeddedFS, err := fs.Sub(static.FS, "assets")
	if err == nil {
		fileSystem = http.FS(embeddedFS)
	} else {
		// This should rarely happen, but handle gracefully
		panic("failed to init embedded static FS: " + err.Error())
	}

	// Override with disk files if DEV_STATIC_FROM_DISK=1 (for development)
	if os.Getenv("DEV_STATIC_FROM_DISK") == "1" {
		diskPath := "./static/assets"
		if _, err := os.Stat(diskPath); err == nil {
			fileSystem = http.Dir(diskPath)
		}
	}
	diskPath := "./static/assets"
	if _, err := os.Stat(diskPath); err == nil {
		fileSystem = http.Dir(diskPath)
	}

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
							http.ServeContent(w, r, path, time.Now(), f.(io.ReadSeeker))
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
							http.ServeContent(w, r, path, time.Now(), f.(io.ReadSeeker))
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
