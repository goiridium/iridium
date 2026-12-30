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
//	    asset.CSS("app", appAssets, "assets/app.css"),
//	    asset.JS("app", appAssets, "assets/app.js").Module(),
//	)
//	asset.Favicon(appAssets, "assets/favicon.ico")

package asset

import (
	"io/fs"

	"github.com/goiridium/iridium/core/logger"
)

const builtInThemeName = "default"

// kind distinguishes a stylesheet from a script for tag rendering + extension.
type kind int

const (
	kindCSS kind = iota
	kindJS
)

// Asset is one registered CSS or JS file (or external URL). Construct it with
// CSS / CSSURL / JS / JSURL, refine it with the builder methods, then hand it
// to Register.
type Asset struct {
	id   string
	pkg  string
	kind kind

	// File-backed source (nil for URL assets). path is relative to fsys.
	fsys fs.FS
	path string

	// version is a short hash of the file's content, taken when the asset is
	// registered. It is the ?v= query on the asset's URL, so the URL changes
	// whenever the content does. Empty for URL assets or an unreadable file.
	version string

	// External / pre-hosted source. When non-empty the asset is only injected
	// into <head> (linked), never served by Iridium.
	url string

	// Options.
	lazy         bool              // not auto-injected; load on demand via StyleHref/ScriptSrc
	module       bool              // <script type="module"> (JS only)
	defer_       bool              // <script defer> (JS only)
	theme        string            // mutually exclusive client-switchable CSS theme
	defaultTheme bool              // preferred theme when no client preference is stored
	attrs        map[string]string // extra attributes on the rendered tag
}

// CSS registers a stylesheet served from fsys at path. id is unique within its
// package and becomes the served file name.
func CSS(id string, fsys fs.FS, path string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindCSS, fsys: fsys, path: path}
}

// CSSURL registers a stylesheet from an absolute/external URL (e.g. a CDN). It
// is linked in <head> but never served or embedded by Iridium.
func CSSURL(id, url string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindCSS, url: url}
}

// JS registers a script served from fsys at path. It runs before Alpine
// starts, however it is loaded, so it can add its Alpine components on
// alpine:init. The panel is hidden until Alpine starts: code that measures or
// draws in the page waits for DOMContentLoaded.
func JS(id string, fsys fs.FS, path string) *Asset {
	return &Asset{id: id, pkg: defaultPackage, kind: kindJS, fsys: fsys, path: path}
}

// JSURL registers a script from an absolute/external URL.
func JSURL(id, url string) *Asset {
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
func (a *Asset) LoadedOnRequest(on ...bool) *Asset {
	a.lazy = len(on) == 0 || on[0]
	return a
}

// Theme marks a stylesheet as one choice in Iridium's client-switchable theme
// group. Theme names are public identifiers used by the browser API and
// iridium:theme HTMX event, so they should be short and stable.
func (a *Asset) Theme(name string) *Asset {
	if a.kind != kindCSS {
		logger.Assert("asset.Theme: only CSS assets can be themes")
		return a
	}
	if name == "" {
		logger.Assert("asset.Theme: name must not be empty")
		return a
	}
	if name == builtInThemeName {
		logger.Assert("asset.Theme: %q is reserved for Iridium's built-in theme", builtInThemeName)
		return a
	}
	a.theme = name
	return a
}

// DefaultTheme makes this theme the initial custom stylesheet when the browser
// has no saved preference. Iridium's built-in theme is used when none is marked.
func (a *Asset) DefaultTheme(on ...bool) *Asset {
	if len(on) > 0 && !on[0] {
		a.defaultTheme = false
		return a
	}
	if a.kind != kindCSS || a.theme == "" {
		logger.Assert("asset.DefaultTheme: call Theme before DefaultTheme")
		return a
	}
	a.defaultTheme = true
	return a
}

// Module renders a JS asset as <script type="module">. No-op for CSS. It runs
// after Iridium's own script and before Alpine starts, so it can also call
// Alpine.data as it runs.
func (a *Asset) Module(on ...bool) *Asset {
	a.module = len(on) == 0 || on[0]
	return a
}

// Defer renders a JS asset with the defer attribute. No-op for CSS. It runs
// when a Module script would.
func (a *Asset) Defer(on ...bool) *Asset {
	a.defer_ = len(on) == 0 || on[0]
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

// FileAsset is an arbitrary embedded file served verbatim at an explicit URL —
// the general escape hatch for non-CSS/JS assets (web app manifest, robots.txt,
// a service worker, .well-known files, Open Graph images, …). Unlike CSS/JS it
// does no <head> injection and forces no extension; the Content-Type is
// inferred from the path's extension and can be overridden.
type FileAsset struct {
	url         string
	fsys        fs.FS
	path        string
	contentType string
	headers     map[string]string
}

// File registers an embedded file to be served at the given absolute URL
// (e.g. "/manifest.webmanifest", "/robots.txt", "/.well-known/security.txt").
// Register it at boot, before app.Serve. Returns the asset for option chaining.
//
//	asset.File("/robots.txt", appAssets, "public/robots.txt")
//	asset.File("/manifest.webmanifest", appAssets, "public/manifest.webmanifest").
//	    ContentType("application/manifest+json")
//
// The URL is mounted exactly as given, so it can live at the site root (which a
// service worker needs for scope). Re-registering the same URL replaces the
// previous entry. If you also want a <head> tag (e.g. <link rel="manifest">),
// add it with asset.RegisterHead or config.RootTags.
func File(url string, fsys fs.FS, path string) *FileAsset {
	if url == "" {
		logger.Assert("asset.File: url must not be empty")
		return &FileAsset{}
	}
	fa := &FileAsset{url: url, fsys: fsys, path: path}
	reg.mu.Lock()
	if reg.files == nil {
		reg.files = map[string]*FileAsset{}
	}
	reg.files[url] = fa
	reg.mu.Unlock()
	return fa
}

// ContentType overrides the Content-Type that would otherwise be inferred from
// the file extension. Needed for types Go's mime package doesn't know, e.g.
// .webmanifest -> "application/manifest+json".
func (f *FileAsset) ContentType(ct string) *FileAsset {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	f.contentType = ct
	return f
}

// Header sets an extra response header on the served file (e.g.
// "Service-Worker-Allowed", "Access-Control-Allow-Origin", a custom
// Cache-Control). Applied after the default Cache-Control, so it can override.
func (f *FileAsset) Header(key, value string) *FileAsset {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	if f.headers == nil {
		f.headers = map[string]string{}
	}
	f.headers[key] = value
	return f
}

// options returns the file's content type and a copy of its headers, read
// under the registry lock: ContentType and Header may still change them.
func (f *FileAsset) options() (string, map[string]string) {
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	headers := make(map[string]string, len(f.headers))
	for key, value := range f.headers {
		headers[key] = value
	}
	return f.contentType, headers
}
