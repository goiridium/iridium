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

// DebugLocalFiles is used internally.
// When set to true, it forces the server to load static files from the local filesystem
// instead of the embedded filesystem. This allows for hot-reloading when developping our css/js files.
// When installed apart of another system, these files are pre-compiled so users don't need access to them
// from the local file system.
var DebugLocalFiles bool

func GeneralRoutes(mux *http.ServeMux) {
	var fileSystem http.FileSystem
	if DebugLocalFiles {
		fileSystem = http.Dir(config.Config.LocalAssetsPath)

	} else {
		embedded, err := fs.Sub(static.FS, "assets")
		if err != nil {
			logger.Assert("failed to init embedded FS, falling back to disk: " + err.Error())
			fileSystem = http.Dir(config.Config.LocalAssetsPath)
		} else {
			fileSystem = http.FS(embedded)
		}
	}

	// Serve files only: http.FileServer would list a directory's contents.
	fileSystem = filesOnly{fileSystem}

	mux.Handle(
		"/static/assets/", http.StripPrefix(
			"/static/assets/",
			http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					if config.Config.IsProduction() {
						// The same URL is answered brotli, gzip or plain depending
						// on Accept-Encoding, so a shared cache must key on it.
						w.Header().Add("Vary", "Accept-Encoding")
						path := r.URL.Path
						// Prefer Brotli if supported
						if strings.Contains(r.Header.Get("Accept-Encoding"), "br") {
							brPath := path + ".br"
							if f, err := fileSystem.Open(brPath); err == nil {
								defer f.Close()
								rs, ok := f.(io.ReadSeeker)
								if !ok {
									http.FileServer(fileSystem).ServeHTTP(w, r)
									return
								}
								modTime := time.Now()
								if fi, statErr := f.Stat(); statErr == nil {
									modTime = fi.ModTime()
								}
								w.Header().Set("Content-Encoding", "br")
								w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
								http.ServeContent(w, r, path, modTime, rs)
								return
							}
						}

						// Fall back to gzip
						if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
							gzPath := path + ".gz"
							if f, err := fileSystem.Open(gzPath); err == nil {
								defer f.Close()
								rs, ok := f.(io.ReadSeeker)
								if !ok {
									http.FileServer(fileSystem).ServeHTTP(w, r)
									return
								}
								modTime := time.Now()
								if fi, statErr := f.Stat(); statErr == nil {
									modTime = fi.ModTime()
								}
								w.Header().Set("Content-Encoding", "gzip")
								w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(path)))
								http.ServeContent(w, r, path, modTime, rs)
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

// filesOnly is a FileSystem that reports directories as missing, so the file
// server answers 404 for them instead of listing their contents.
type filesOnly struct {
	http.FileSystem
}

func (f filesOnly) Open(name string) (http.File, error) {
	file, err := f.FileSystem.Open(name)
	if err != nil {
		return nil, err
	}
	if info, err := file.Stat(); err != nil || info.IsDir() {
		_ = file.Close()
		return nil, fs.ErrNotExist
	}
	return file, nil
}
