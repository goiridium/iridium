// Package asset is Iridium's shared asset-management system. It lets an
// application — or a third-party plugin — register CSS and JavaScript files
// (and a favicon) that Iridium then serves and injects into the <head> of
// every page, with the CSP nonce applied automatically.
//
// Go embeds assets at compile time, so you register an fs.FS (typically a
// //go:embed) and Iridium serves the bytes straight from it. A single binary
// still ships everything.
//
// Typical use, from your app's bootstrap (before app.Serve):
//
//	//go:embed assets
//	var appAssets embed.FS
//
//	asset.Register(
//	    asset.Css("app", appAssets, "assets/app.css"),
//	    asset.Js("app", appAssets, "assets/app.js").Module(),
//	)
//	asset.Favicon(appAssets, "assets/favicon.ico")

package asset

import "io/fs"

// kind distinguishes a stylesheet from a script for tag rendering + extension.
type kind int

const (
	kindCSS kind = iota
	kindJS
)

// Asset is one registered CSS or JS file (or external URL). Construct it with
// Css / CssURL / Js / JsURL, refine it with the builder methods, then hand it
// to Register.
type Asset struct {
	id   string
	pkg  string
	kind kind

	// File-backed source (nil for URL assets). path is relative to fsys.
	fsys fs.FS
	path string

	// External / pre-hosted source. When non-empty the asset is only injected
	// into <head> (linked), never served by Iridium.
	url string

	// Options.
	lazy   bool              // not auto-injected; load on demand via StyleHref/ScriptSrc
	module bool              // <script type="module"> (JS only)
	defer_ bool              // <script defer> (JS only)
	attrs  map[string]string // extra attributes on the rendered tag
}

// Css registers a stylesheet served from fsys at path. id is unique within its
// package and becomes the served file name.
func Css(id string, fsys fs.FS, path string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindCSS, fsys: fsys, path: path}
}

// CssURL registers a stylesheet from an absolute/external URL (e.g. a CDN). It
// is linked in <head> but never served or embedded by Iridium.
func CssURL(id, url string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindCSS, url: url}
}

// Js registers a script served from fsys at path.
func Js(id string, fsys fs.FS, path string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindJS, fsys: fsys, path: path}
}

// JsURL registers a script from an absolute/external URL.
func JsURL(id, url string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindJS, url: url}
}

// Package namespaces the asset under a plugin/package name so ids can't clash
// with another package's assets. Defaults to "app".
func (a *Asset) Package(name string) *Asset {
	if name != "" {
		a.pkg = name
	}
	return a
}

// LoadedOnRequest opts the asset out of automatic <head> injection. Fetch its
// URL yourself with StyleHref / ScriptSrc to load it on demand (e.g. only on a
// page that needs it).
func (a *Asset) LoadedOnRequest() *Asset {
	a.lazy = true
	return a
}

// Module renders a JS asset as <script type="module">. No-op for CSS.
func (a *Asset) Module() *Asset {
	a.module = true
	return a
}

// Defer renders a JS asset with the defer attribute. No-op for CSS.
func (a *Asset) Defer() *Asset {
	a.defer_ = true
	return a
}

// Attr sets an extra attribute on the rendered <link>/<script> tag (e.g.
// crossorigin, integrity, data-*). Values are HTML-attribute-escaped.
func (a *Asset) Attr(key, value string) *Asset {
	if a.attrs == nil {
		a.attrs = map[string]string{}
	}
	a.attrs[key] = value
	return a
}

// ID returns the asset's unique id.
func (a *Asset) ID() string { return a.id }
