package network

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/wrapper"
	"github.com/iridiumgo/iridium/static"
)

// DebugLocalFiles is used internally.
// When set to true, it forces the server to load static files from the local filesystem
// instead of the embedded filesystem. This allows for hot-reloading when developping our css/js files.
// When installed apart of another system, these files are pre-compiled so users don't need access to them
// from the local file system.
var DebugLocalFiles bool

func GeneralRoutes(mux wrapper.Registrar) {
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

	// Serve files only: a directory is not listed.
	fileSystem = filesOnly{fileSystem}
	// The embedded bundle can't change while the program runs, so each
	// file's content hash is computed once. Files read from disk have
	// modification times to revalidate against instead.
	immutable := !DebugLocalFiles

	mux.Handle("/static/assets/", http.StripPrefix("/static/assets/", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			serveAsset(w, r, fileSystem, immutable)
		},
	)))
}

// serveAsset answers one of Iridium's own assets. In production it sends the
// brotli or gzip copy when the client accepts it. The URLs carry no version,
// so the browser must check the asset again on every page load
// (Cache-Control: no-cache): an ETag from the content sent, or its
// modification time, lets it do that without downloading an unchanged file.
func serveAsset(w http.ResponseWriter, r *http.Request, fileSystem http.FileSystem, immutable bool) {
	name := r.URL.Path
	file, encoding := openAsset(w, r, fileSystem, name)
	if file == nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if encoding != "" {
		w.Header().Set("Content-Encoding", encoding)
		// The compressed bytes would be sniffed as a binary file.
		w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(name)))
	}
	w.Header().Set("Cache-Control", "no-cache")
	if info.ModTime().IsZero() {
		if tag := assetTag(file, name+encodingSuffix(encoding), immutable); tag != "" {
			w.Header().Set("ETag", tag)
		}
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}

// openAsset opens the copy of the asset name to send: in production the
// brotli or gzip one when the client accepts that encoding and the copy
// exists, otherwise the file itself. It returns the encoding of the copy (""
// for the file itself), and a nil file when there is none.
func openAsset(w http.ResponseWriter, r *http.Request, fileSystem http.FileSystem, name string) (http.File, string) {
	if config.Config.IsProduction() {
		// The same URL is answered brotli, gzip or plain depending on
		// Accept-Encoding, so a shared cache must key on it.
		w.Header().Add("Vary", "Accept-Encoding")
		accepted := r.Header.Get("Accept-Encoding")
		for _, encoding := range []string{"br", "gzip"} {
			if !strings.Contains(accepted, encoding) {
				continue
			}
			if file, err := fileSystem.Open(name + encodingSuffix(encoding)); err == nil {
				return file, encoding
			}
		}
	}
	file, err := fileSystem.Open(name)
	if err != nil {
		return nil, ""
	}
	return file, ""
}

func encodingSuffix(encoding string) string {
	switch encoding {
	case "br":
		return ".br"
	case "gzip":
		return ".gz"
	}
	return ""
}

// assetTags remembers the ETag of each embedded file assetTag has hashed.
var assetTags sync.Map

// assetTag returns an ETag from the file's content, rewinding it to its
// start; "" when it can't be read. The tag of an immutable file is computed
// once.
func assetTag(file io.ReadSeeker, key string, immutable bool) string {
	if immutable {
		if tag, ok := assetTags.Load(key); ok {
			return tag.(string)
		}
	}
	hash := sha256.New()
	_, copyErr := io.Copy(hash, file)
	if _, err := file.Seek(0, io.SeekStart); err != nil || copyErr != nil {
		return ""
	}
	tag := `"` + hex.EncodeToString(hash.Sum(nil)[:16]) + `"`
	if immutable {
		assetTags.Store(key, tag)
	}
	return tag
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
