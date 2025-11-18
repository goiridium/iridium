package network

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/static"
)

func GeneralRoutes(mux *http.ServeMux) {
	var fileSystem http.FileSystem
	if config.Config.AppEnv == "production" {
		embedded, err := fs.Sub(static.FS, "assets")
		if err != nil {
			logger.Assert("failed to init embedded FS, falling back to disk: " + err.Error())
			fileSystem = http.Dir("./static/assets")
		} else {
			fileSystem = http.FS(embedded)
		}
	} else {
		// -----------------------------
		// 2. Non-production → Disk
		// -----------------------------
		fileSystem = http.Dir("./static/assets")
	}

	mux.Handle(
		"/static/assets/", http.StripPrefix(
			"/static/assets/",
			http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if config.Config.AppEnv == "production" {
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
					}

					// Default: serve uncompressed
					http.FileServer(fileSystem).ServeHTTP(w, r)
				},
			),
		),
	)
}
