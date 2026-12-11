package network

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/goiridium/iridium/static"
)

// DebugLocalFiles is used internally.
// When set to true, it forces the server to load static files from the local filesystem
// instead of the embedded filesystem. This allows for hot-reloading when developping our css/js files.
// When installed apart of another system, these files are pre-compiled so users don't need access to them
// from the local file system.
var DebugLocalFiles bool

func GeneralRoutes(mux wrapper.Registrar) {
	embedded, err := fs.Sub(static.FS, "assets")
	if err != nil {
		logger.Assert("failed to init embedded FS, falling back to disk: " + err.Error())
	}
	fromDisk := DebugLocalFiles || err != nil
	// The embedded bundle can't change while the program runs, so each
	// file's content hash is computed once. Files read from disk have
	// modification times to revalidate against instead.
	immutable := !fromDisk

	mux.Handle("/static/assets/", http.StripPrefix("/static/assets/", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var fileSystem http.FileSystem
			if fromDisk {
				// The LocalAssetsPath of the app the request belongs to.
				fileSystem = http.Dir(config.From(r.Context()).LocalAssetsPath)
			} else {
				fileSystem = http.FS(embedded)
			}
			// Serve files only: a directory is not listed.
			serveAsset(w, r, filesOnly{fileSystem}, immutable)
		},
	)))
}

// serveAsset answers one of Iridium's own assets. In production it sends an
// embedded JS, CSS or SVG file gzip-compressed when the client accepts gzip;
// the compressed copy is made on the first request and kept, since embedded
// files can't change. The URLs carry no version, so the browser must check
// the asset again on every page load (Cache-Control: no-cache): an ETag from
// the content sent, or its modification time, lets it do that without
// downloading an unchanged file.
func serveAsset(w http.ResponseWriter, r *http.Request, fileSystem http.FileSystem, immutable bool) {
	name := r.URL.Path
	file, err := fileSystem.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")

	if config.From(r.Context()).IsProduction() {
		// The same URL is answered gzip or plain depending on
		// Accept-Encoding, so a shared cache must key on it.
		w.Header().Add("Vary", "Accept-Encoding")
		if immutable && compressible(name) && acceptsGzip(r) {
			if gz := gzippedAsset(name, file); gz != nil {
				w.Header().Set("Content-Encoding", "gzip")
				// The compressed bytes would be sniffed as a binary file.
				w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(name)))
				w.Header().Set("ETag", gz.tag)
				http.ServeContent(w, r, name, info.ModTime(), bytes.NewReader(gz.data))
				return
			}
		}
	}

	if info.ModTime().IsZero() {
		if tag := assetTag(file, name, immutable); tag != "" {
			w.Header().Set("ETag", tag)
		}
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}

// compressible reports whether an asset is text that gzip shrinks. Images and
// fonts are compressed already.
func compressible(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".js", ".mjs", ".css", ".svg", ".json", ".map", ".txt", ".html", ".xml", ".wasm":
		return true
	}
	return false
}

// acceptsGzip reports whether the request's Accept-Encoding allows gzip: listed
// by name or as "*", without q=0.
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		coding = strings.ToLower(strings.TrimSpace(coding))
		if coding != "gzip" && coding != "*" {
			continue
		}
		if q, ok := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q="); ok {
			if value, err := strconv.ParseFloat(q, 64); err == nil && value == 0 {
				continue
			}
		}
		return true
	}
	return false
}

// gzipAsset is the gzip-compressed copy of an embedded asset and its ETag.
type gzipAsset struct {
	once sync.Once
	data []byte
	tag  string
}

// gzippedAssets holds the compressed copy of each embedded asset sent so far.
var gzippedAssets sync.Map

// gzippedAsset returns the gzip copy of the embedded asset name, compressing
// it from file the first time; nil when it can't be read or compressing it
// doesn't make it smaller. It rewinds file to its start.
func gzippedAsset(name string, file io.ReadSeeker) *gzipAsset {
	entry, _ := gzippedAssets.LoadOrStore(name, &gzipAsset{})
	gz := entry.(*gzipAsset)
	gz.once.Do(func() {
		raw, err := io.ReadAll(file)
		if err != nil {
			return
		}
		var out bytes.Buffer
		writer, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
		if err != nil {
			return
		}
		if _, err := writer.Write(raw); err != nil || writer.Close() != nil || out.Len() >= len(raw) {
			return
		}
		sum := sha256.Sum256(out.Bytes())
		gz.data = out.Bytes()
		gz.tag = `"` + hex.EncodeToString(sum[:16]) + `"`
	})
	if _, err := file.Seek(0, io.SeekStart); err != nil || gz.data == nil {
		return nil
	}
	return gz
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
