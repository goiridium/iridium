package asset

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/network/wrapper"
)

const (
	defaultPackage = "app"
	// versionParam is the query parameter carrying an asset's content version.
	versionParam = "v"
	// versionLength is how many hex digits of the content hash the version
	// keeps: 48 bits, plenty to tell one build of a file from another.
	versionLength = 12
	// immutableCaching is sent for a request whose ?v= matches the content:
	// that URL can never name different bytes, so the browser keeps it for a
	// year without asking again.
	immutableCaching = "public, max-age=31536000, immutable"
	// servePrefix is the URL namespace under which all file-backed registered
	// assets are served. Kept distinct from Iridium's own /static/assets/ so
	// consumer ids can never collide with core asset names.
	servePrefix = "/static/registered/"
	// faviconRoute is where the registered favicon is served. Browsers also
	// request /favicon.ico by default, so we mount there too.
	faviconRoute = "/favicon.ico"
)

// reg is the process-wide asset registry. Registration happens once at boot
// (single goroutine); reads happen per request, so a RWMutex is sufficient.
var reg = &registry{
	byURL:   map[string]*Asset{},
	cssVars: map[string]string{},
}

type registry struct {
	mu        sync.RWMutex
	assets    []*Asset              // ordered as registered (head injection order)
	byURL     map[string]*Asset     // served path (no query) -> asset (file-backed only)
	cssVars   map[string]string     // :root CSS custom properties
	favicon   *Asset                // optional; served at /favicon.ico
	seen      map[string]bool       // pkg+kind+id dedupe
	headFuncs []HeadFunc            // per-request, ctx-aware <head> renderers
	files     map[string]*FileAsset // arbitrary files keyed by their served URL
	buildID   string                // BuildID's answer for these assets; "" until asked
}

type themeOption struct {
	Name string `json:"name"`
	Href string `json:"href"`
}

// Register adds one or more assets to the registry. Call it from your app's
// bootstrap, before app.Serve. Re-registering the same package+kind+id is
// ignored (first registration wins) so a plugin and an app can't double-inject.
func Register(assets ...*Asset) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	if reg.seen == nil {
		reg.seen = map[string]bool{}
	}
	for _, a := range assets {
		if a == nil {
			continue
		}
		if a.id == "" {
			logger.Assert("asset.Register: asset id must not be empty")
			continue
		}
		key := fmt.Sprintf("%s/%d/%s", a.pkg, a.kind, a.id)
		if reg.seen[key] {
			logger.Warn("asset.Register: duplicate asset %q (package %q) ignored", a.id, a.pkg)
			continue
		}
		reg.seen[key] = true
		reg.assets = append(reg.assets, a)
		reg.buildID = ""
		if a.url == "" {
			a.version = fileVersion(a.fsys, a.path)
			reg.byURL[a.servedPath()] = a
		}
	}
}

// RegisterCSSVariables exposes backend values to CSS as :root custom
// properties, rendered into a <style> block in <head>. Access them in any
// stylesheet with var(--key).
func RegisterCSSVariables(vars map[string]string) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for k, v := range vars {
		reg.cssVars[k] = v
	}
}

// Favicon registers a favicon served from fsys at path. It is served at
// /favicon.ico (the browser default) and linked in <head>. Register it
// before the app serves: without one, Iridium leaves /favicon.ico to the app.
func Favicon(fsys fs.FS, p string) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.favicon = &Asset{id: "favicon", pkg: defaultPackage, fsys: fsys, path: p}
}

// FaviconURL registers a favicon from an external URL (linked only).
func FaviconURL(url string) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.favicon = &Asset{id: "favicon", pkg: defaultPackage, url: url}
}

// servedURL is the public URL of an asset. For a file-backed asset it is the
// served path plus a ?v= query from the file's content, so a new build's
// content gets a new URL and a browser never keeps running an old script or
// stylesheet. A query rather than a hashed file name keeps the path itself
// stable: path.Dir of it still finds sibling files, and a module's
// import.meta.url still resolves relative URLs against the package folder.
func (a *Asset) servedURL() string {
	if a.url != "" {
		return a.url
	}
	if a.version == "" {
		return a.servedPath()
	}
	return a.servedPath() + "?" + versionParam + "=" + a.version
}

// servedPath is the path Iridium serves a file-backed asset at, without the
// version. It also answers on its own, for links that predate versioning.
func (a *Asset) servedPath() string {
	ext := "css"
	if a.kind == kindJS {
		ext = "js"
	}
	return servePrefix + a.pkg + "/" + a.id + "." + ext
}

// StyleHref returns the URL for a registered CSS asset, for lazy/manual loading.
// pkg is optional (defaults to "app").
func StyleHref(id string, pkg ...string) string { return hrefFor(id, kindCSS, pkg...) }

// ScriptSrc returns the URL for a registered JS asset.
func ScriptSrc(id string, pkg ...string) string { return hrefFor(id, kindJS, pkg...) }

func hrefFor(id string, k kind, pkg ...string) string {
	p := defaultPackage
	if len(pkg) > 0 && pkg[0] != "" {
		p = pkg[0]
	}
	reg.mu.RLock()
	defer reg.mu.RUnlock()
	for _, a := range reg.assets {
		if a.id == id && a.kind == k && a.pkg == p {
			return a.servedURL()
		}
	}
	return ""
}

// HeadTags renders the <head> markup for every non-lazy registered asset (and
// the CSS-variables block and favicon link), with the CSP nonce applied. It is
// injected by the root template; consumers don't call it directly. The result
// is trusted HTML built from developer-registered values (attribute values are
// escaped defensively).
func HeadTags(nonce string) string {
	reg.mu.RLock()
	defer reg.mu.RUnlock()

	var b strings.Builder

	if reg.favicon != nil {
		href := reg.favicon.url
		if href == "" {
			href = faviconRoute
		}
		fmt.Fprintf(&b, `<link rel="icon" href="%s"/>`, html.EscapeString(href))
	}

	if len(reg.cssVars) > 0 {
		b.WriteString(`<style`)
		writeNonce(&b, nonce)
		b.WriteString(`>:root{`)
		// Deterministic order.
		keys := make([]string, 0, len(reg.cssVars))
		for k := range reg.cssVars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !validCustomPropertyName(k) {
				logger.Warn("asset.RegisterCSSVariables: %q is not a valid CSS custom property name; skipped", k)
				continue
			}
			fmt.Fprintf(&b, "--%s:%s;", k, styleText(reg.cssVars[k]))
		}
		b.WriteString(`}</style>`)
	}

	themes := make([]themeOption, 0)
	seenThemes := make(map[string]bool)
	var selectedTheme *Asset
	for _, a := range reg.assets {
		if a.theme == "" {
			continue
		}
		if seenThemes[a.theme] {
			continue
		}
		seenThemes[a.theme] = true
		themes = append(themes, themeOption{Name: a.theme, Href: a.servedURL()})
		if selectedTheme == nil && a.defaultTheme {
			selectedTheme = a
		}
	}

	themeWritten := false
	for _, a := range reg.assets {
		if a.theme != "" {
			if !themeWritten {
				writeThemeLink(&b, selectedTheme, themes, nonce)
				themeWritten = true
			}
			continue
		}
		if a.lazy {
			continue
		}
		href := a.servedURL()
		switch a.kind {
		case kindCSS:
			b.WriteString(`<link rel="stylesheet" href="`)
			b.WriteString(html.EscapeString(href))
			b.WriteString(`"`)
			writeNonce(&b, nonce)
			writeAttrs(&b, a.attrs)
			b.WriteString(`/>`)
		case kindJS:
			b.WriteString(`<script src="`)
			b.WriteString(html.EscapeString(href))
			b.WriteString(`"`)
			if a.module {
				b.WriteString(` type="module"`)
			}
			if a.defer_ {
				b.WriteString(` defer`)
			}
			writeNonce(&b, nonce)
			writeAttrs(&b, a.attrs)
			b.WriteString(`></script>`)
		}
	}

	return b.String()
}

// validCustomPropertyName reports whether name can follow "--" as a CSS custom
// property name without escaping.
func validCustomPropertyName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// styleText prepares a value for a raw-text <style> element. HTML entities are
// not decoded there, so HTML escaping would corrupt quotes and ampersands. Only
// "<" is rewritten, as the CSS escape \3c, so a value cannot close the element.
func styleText(value string) string {
	return strings.ReplaceAll(value, "<", `\3c `)
}

// themeLinkScript picks the theme stylesheet before the browser fetches one:
// the theme the browser saved (static/js/utils/theme.js stores it under
// iridium-theme) when it is registered, Iridium's built-in theme for
// "default", and else the server's default. With the default theme in the
// link's href, a browser that had saved another fetched both stylesheets and
// showed the default until the switcher ran.
const themeLinkScript = `(function(){var l=document.getElementById("iridium-theme");if(!l)return;` +
	`var saved=null,themes=[],href=l.dataset.defaultHref||"";` +
	`try{saved=localStorage.getItem("iridium-theme")}catch(e){}` +
	`try{themes=JSON.parse(l.dataset.themes||"[]")}catch(e){}` +
	`if(saved==="default"){l.dataset.theme="";return}` +
	`for(var i=0;i<themes.length;i++){var t=themes[i];` +
	`if(t&&t.name===saved&&typeof t.href==="string"){l.dataset.theme=saved;document.documentElement.dataset.theme=saved;href=t.href;break}}` +
	`if(href)l.setAttribute("href",href)})()`

// writeThemeLink writes the theme stylesheet link without an href, and the
// script that gives it one, so the browser fetches only the theme it shows.
func writeThemeLink(b *strings.Builder, selected *Asset, themes []themeOption, nonce string) {
	encodedThemes, _ := json.Marshal(themes)
	// A stylesheet a script gives its href does not hold the first paint
	// unless it asks to, and the page would show Iridium's built-in theme
	// until the chosen one loaded.
	b.WriteString(`<link id="iridium-theme" rel="stylesheet" blocking="render"`)
	if selected != nil {
		b.WriteString(` data-default-href="`)
		b.WriteString(html.EscapeString(selected.servedURL()))
		b.WriteString(`"`)
	}
	b.WriteString(` data-theme="`)
	if selected != nil {
		b.WriteString(html.EscapeString(selected.theme))
	}
	b.WriteString(`" data-themes="`)
	b.WriteString(html.EscapeString(string(encodedThemes)))
	b.WriteString(`"`)
	writeNonce(b, nonce)
	if selected != nil {
		writeAttrs(b, selected.attrs)
	}
	b.WriteString(`/><script`)
	writeNonce(b, nonce)
	b.WriteString(`>`)
	b.WriteString(themeLinkScript)
	b.WriteString(`</script>`)
}

func writeNonce(b *strings.Builder, nonce string) {
	if nonce != "" {
		b.WriteString(` nonce="`)
		b.WriteString(html.EscapeString(nonce))
		b.WriteString(`"`)
	}
}

func writeAttrs(b *strings.Builder, attrs map[string]string) {
	if len(attrs) == 0 {
		return
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, ` %s="%s"`, html.EscapeString(k), html.EscapeString(attrs[k]))
	}
}

// RegisterRoutes mounts the handler that serves file-backed registered assets.
// Called by Iridium during route setup; consumers don't call it.
func RegisterRoutes(mux wrapper.Registrar) {
	mux.HandleFunc(servePrefix, serveAsset)

	// Mount each arbitrary file (asset.File) at its own explicit URL. Done here
	// (route-setup time) because the URL is consumer-chosen rather than under a
	// fixed prefix. The handler reads the asset's options per request, under
	// the registry lock, so later ContentType/Header calls are picked up.
	reg.mu.RLock()
	// A favicon from a file is served at the browser's default URL. Without
	// one the URL is the app's, which may serve its own there.
	faviconFile := reg.favicon != nil && reg.favicon.fsys != nil
	files := make([]*FileAsset, 0, len(reg.files))
	for _, fa := range reg.files {
		files = append(files, fa)
	}
	reg.mu.RUnlock()
	if faviconFile {
		mux.HandleFunc(faviconRoute, serveFavicon)
	}
	for _, fa := range files {
		fa := fa
		mux.HandleFunc(fa.url, func(w http.ResponseWriter, r *http.Request) {
			if fa.fsys == nil {
				http.NotFound(w, r)
				return
			}
			contentType, headers := fa.options()
			streamFile(w, r, fa.fsys, fa.path, contentType, headers)
		})
	}
}

func serveAsset(w http.ResponseWriter, r *http.Request) {
	reg.mu.RLock()
	a := reg.byURL[r.URL.Path]
	reg.mu.RUnlock()
	if a == nil || a.fsys == nil {
		http.NotFound(w, r)
		return
	}
	var headers map[string]string
	if requested := r.URL.Query().Get(versionParam); requested != "" {
		if requested == fileVersion(a.fsys, a.path) {
			headers = map[string]string{"Cache-Control": immutableCaching}
		} else {
			// A page from before the file changed (or a mistyped version):
			// the current content isn't what this URL was named for, so it
			// mustn't be kept under it.
			headers = map[string]string{"Cache-Control": "no-cache"}
		}
	}
	streamFile(w, r, a.fsys, a.path, "", headers)
}

func serveFavicon(w http.ResponseWriter, r *http.Request) {
	reg.mu.RLock()
	fav := reg.favicon
	reg.mu.RUnlock()
	if fav == nil || fav.fsys == nil {
		http.NotFound(w, r)
		return
	}
	streamFile(w, r, fav.fsys, fav.path, "", nil)
}

// streamFile serves the file at p from fsys. contentType overrides the
// extension-inferred Content-Type when non-empty; extraHeaders are applied last
// (so a consumer can set caching/CORS/etc. or override the type).
func streamFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, p, contentType string, extraHeaders map[string]string) {
	f, err := fsys.Open(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, statErr := f.Stat()
	if statErr == nil && info.IsDir() {
		// A path registered to a directory is a configuration mistake; serving
		// it would return an empty 200 body.
		http.NotFound(w, r)
		return
	}

	ct := contentType
	if ct == "" {
		ct = mime.TypeByExtension(path.Ext(p))
	}
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	// Modest caching in production for a path without its content version
	// (serveAsset makes a matching ?v= immutable). In dev, don't cache so
	// edits show on reload.
	if config.From(r.Context()).IsProduction() {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	for k, v := range extraHeaders {
		w.Header().Set(k, v)
	}

	rs, ok := f.(io.ReadSeeker)
	if !ok {
		// Fallback: copy without range support.
		_, _ = io.Copy(w, f)
		return
	}
	modTime := time.Now()
	if statErr == nil {
		modTime = info.ModTime()
		// A file with no modification time (an embed.FS) gives no
		// Last-Modified, so its content gives the validator instead.
		if modTime.IsZero() && w.Header().Get("ETag") == "" {
			if tag := contentTag(fsys, p, rs); tag != "" {
				w.Header().Set("ETag", tag)
			}
		}
	}
	http.ServeContent(w, r, path.Base(p), modTime, rs)
}

// contentTags remembers the ETag of each embed.FS file contentTag has hashed:
// that content can't change while the program runs. A file from any other
// file system is hashed on every request.
var contentTags sync.Map

type contentTagKey struct {
	fsys embed.FS
	path string
}

// fileVersion returns the content version of the file at p: the start of its
// content hash, or "" when it can't be read. An embed.FS file is hashed once.
func fileVersion(fsys fs.FS, p string) string {
	if fsys == nil {
		return ""
	}
	f, err := fsys.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.IsDir() {
		return ""
	}
	content, ok := f.(io.ReadSeeker)
	if !ok {
		return ""
	}
	tag := contentTag(fsys, p, content)
	if len(tag) < versionLength+1 {
		return ""
	}
	return tag[1 : versionLength+1]
}

// contentTag returns an ETag from the file's content, rewinding content to its
// start; "" when it can't be read.
func contentTag(fsys fs.FS, p string, content io.ReadSeeker) string {
	embedded, cacheable := fsys.(embed.FS)
	key := contentTagKey{fsys: embedded, path: p}
	if cacheable {
		if tag, ok := contentTags.Load(key); ok {
			return tag.(string)
		}
	}
	hash := sha256.New()
	_, copyErr := io.Copy(hash, content)
	if _, err := content.Seek(0, io.SeekStart); err != nil || copyErr != nil {
		return ""
	}
	tag := `"` + hex.EncodeToString(hash.Sum(nil)[:16]) + `"`
	if cacheable {
		contentTags.Store(key, tag)
	}
	return tag
}
