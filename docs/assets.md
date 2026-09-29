# Asset management

Iridium has a shared asset system that lets your application — or a third‑party
plugin — register CSS and JavaScript files (and a favicon) that Iridium then
**serves** and **injects into the `<head>`** of every page, with the
Content‑Security‑Policy nonce applied for you.

This is how you ship the JS/CSS your custom `templ` components need, a favicon,
or a compiled Tailwind stylesheet.

## Mental model (vs. Filament)

Filament copies registered files into `/public` when you run
`php artisan filament:assets`. **Iridium has no copy step.** Go embeds your
assets at compile time, so you register an `fs.FS` (normally a `//go:embed`) and
Iridium serves the bytes straight from it. Your whole app — core, plugins, your
assets — still ships as a **single binary**.

Each asset has a unique **id** (used as its served file name) and an optional
**package** name (so a plugin's ids can't collide with yours).

## Where to register

Register assets during bootstrap, **before `app.Serve(...)`**:

```go
package main

import (
    "embed"
    "log"
    "net/http"
    "os"

    "github.com/iridiumgo/iridium/config"
    "github.com/iridiumgo/iridium/core/asset"
    "github.com/iridiumgo/iridium/core/iridium"
)

//go:embed assets
var appAssets embed.FS

func registerAssets() {
    asset.Register(
        asset.CSS("app", appAssets, "assets/app.css"),
        asset.JS("app", appAssets, "assets/app.js").Module(),
    )
    asset.Favicon(appAssets, "assets/favicon.ico")
}

func main() {
    registerAssets()

    cfg := config.NewIridiumConfig()
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")
    cfg.AppEnv = os.Getenv("APP_ENV") // "development" for local work; unset in production

    mux := http.NewServeMux()
    app := iridium.NewIridiumApp(cfg).RegisterPanels(/* ... */)
    if err := app.Serve(mux); err != nil {
        log.Fatal(err)
    }
}
```

That's it — `app.css` and `app.js` now load in the `<head>` of every page, and
`/favicon.ico` is served. There is no separate "build assets" command.

## Registering CSS

```go
asset.Register(
    asset.CSS("custom-stylesheet", appAssets, "assets/custom.css"),
)
```

- The first argument is the **id**; the file is served at
  `/static/registered/app/custom-stylesheet.css`.
- It's linked into every page's `<head>` automatically.

### From a URL / CDN

External stylesheets are linked but **not** served or embedded by Iridium:

```go
asset.Register(
    asset.CSSURL("fontawesome", "https://cdn.example.com/fa.css"),
)
```

> External origins must be allowed by your CSP. See [CSP](#content-security-policy) below.

## Registering JavaScript

```go
asset.Register(
    asset.JS("custom-script", appAssets, "assets/custom.js"),       // classic <script>
    asset.JS("app-module", appAssets, "assets/app.js").Module(),    // <script type="module">
    asset.JS("analytics", appAssets, "assets/analytics.js").Defer(),
)
asset.Register(
    asset.JSURL("stripe", "https://js.stripe.com/v3/"),             // external
)
```

`.Module()` and `.Defer()` add `type="module"` / `defer` to the tag.
`.Attr("crossorigin", "anonymous")` adds arbitrary attributes (e.g. `integrity`).

## Registering assets for a plugin

If you're writing a plugin, namespace your assets with `.Package(...)` so your
ids never clash with the host app or another plugin:

```go
asset.Register(
    asset.CSS("styles", pluginAssets, "assets/styles.css").Package("acme/blog"),
    asset.JS("editor", pluginAssets, "assets/editor.js").Package("acme/blog").Module(),
)
```

These serve under `/static/registered/acme/blog/...`. Re‑registering the same
`package + kind + id` is ignored (first registration wins), so a plugin and an
app can't double‑inject the same file.

## Client-switchable themes

Mark compiled stylesheets as themes when exactly one of them should be active.
Registered themes remain inactive unless one uses `.DefaultTheme()` or the
browser has a saved preference:

```go
asset.Register(
    asset.CSS("slate", appAssets, "assets/themes/slate.css").
        Theme("slate").
        DefaultTheme(),
    asset.CSS("ocean", appAssets, "assets/themes/ocean.css").
        Theme("ocean"),
)
```

Iridium emits one stylesheet link and exposes only the registered theme names
to the browser. Change it directly from Alpine or JavaScript:

```html
<button type="button" @click="$store.theme.set('ocean')">
    Ocean
</button>
```

Outside Alpine, call `window.Iridium.setTheme("ocean")`. Available names are
exposed as `$store.theme.available` and `window.Iridium.themes`.

Return to Iridium's built-in theme with `$store.theme.clear()` or
`window.Iridium.clearTheme()`. Passing `"default"` or `""` to `setTheme` does
the same. An HTMX response can use either value:

```go
ctx.AppendHXTrigger("iridium:theme", map[string]string{
    "theme": "default",
})
```

The choice is stored in `localStorage` under `iridium-theme`. It remains
separate from Iridium's light/dark preference, so every theme can continue to
provide its own `:root` and `.dark` variables.

An HTMX response can change the theme using the same allowlisted client path:

```go
ctx.AppendHXTrigger("iridium:theme", map[string]string{
    "theme": "ocean",
})
```

After a successful change, Iridium dispatches `iridium:theme-changed` with the
selected theme in `event.detail.theme`. Tailwind source containing directives
such as `@theme` or `@apply` must be compiled before it is embedded and
registered.

## Lazy loading (load on request)

By default every registered asset loads on every page. Mark heavy or
page‑specific assets as load‑on‑request so they are **not** auto‑injected:

```go
asset.Register(
    asset.CSS("editor", appAssets, "assets/editor.css").LoadedOnRequest(),
)
```

Then fetch the URL where you need it and load it yourself (e.g. with Alpine):

```go
// In a templ component:
<div x-data x-init={ "loadCss('" + asset.StyleHref("editor") + "')" }>
    ...
</div>
```

`asset.StyleHref(id, pkg...)` and `asset.ScriptSrc(id, pkg...)` return the served
URL of a registered asset (empty string if it isn't registered).

## CSS variables

Expose backend values to your CSS as `:root` custom properties:

```go
asset.RegisterCSSVariables(map[string]string{
    "brand-color":      "#0a7cff",
    "background-image":  "url(/static/registered/app/bg.jpg)",
})
```

```css
.btn-brand { background: var(--brand-color); }
body       { background-image: var(--background-image); }
```

These render into a nonce'd `<style>:root{ ... }</style>` block in the `<head>`.

## Favicon

```go
asset.Favicon(appAssets, "assets/favicon.ico") // served at /favicon.ico + <link rel="icon">
// or
asset.FaviconURL("https://cdn.example.com/favicon.ico")
```

## Custom templ components with their own JS/CSS

A `templ` component doesn't bundle assets. Register the component's CSS/JS once
at boot, then write the component normally:

```go
//go:embed assets
var appAssets embed.FS

func init() {
    asset.Register(
        asset.CSS("rating", appAssets, "assets/rating.css"),
        asset.JS("rating", appAssets, "assets/rating.js").Module(),
    )
}
```

```templ
templ StarRating(value int) {
    <div class="star-rating" data-value={ strconv.Itoa(value) }>
        // ...
    </div>
}
```

The stylesheet and script are already in the page `<head>`, so the component
just renders its markup. For a one‑off inline script inside a component, see CSP
below — you must attach the nonce yourself.

## Content Security Policy

Iridium runs with a CSP and (in `CSPMode`) a strict, nonce‑based policy.

- **Registered assets are handled for you.** Every `<link>`/`<script>` the asset
  system injects gets the request nonce automatically, and is served from your
  own origin, so it satisfies the policy.
- **Inline scripts/styles inside your own templ components are NOT automatic.**
  If you hand‑write an inline `<script>`, attach the nonce or it will be blocked:

  ```templ
  import "github.com/iridiumgo/iridium/core/security/csp"

  templ MyWidget() {
      <script nonce={ csp.Nonce(ctx) }>
          /* ... */
      </script>
  }
  ```

  Prefer registering a real `.js` file via `asset.JS(...)` over inline scripts.
- **External origins** (CDN `CssURL`/`JsURL`) must be added to your CSP's
  `script-src` / `style-src`. Self‑hosting via `asset.CSS`/`asset.JS` avoids this.

## Compiling your own Tailwind CSS

Iridium ships its framework styles as `iridium.css` and its built-in colour
tokens as `ir-theme.css`. If you want to use Tailwind utility classes in
**your** components, you build your own Tailwind file and register it — Iridium
does not run Tailwind for you.

A Tailwind build only includes the classes it finds in your `content` globs, so
point them at your templ/Go files (and any plugin you use that relies on the
host to compile its classes):

```js
// tailwind.config.js
export default {
  content: [
    './**/*.templ',                 // your components
    './**/*_templ.go',              // generated templ (covers class strings)
    // If a plugin documents that you must compile its classes, add its files:
    // './vendor/acme/blog/**/*.templ',
  ],
  // ...
}
```

Build it (input is your own CSS entrypoint with the Tailwind directives):

```bash
npx tailwindcss -i ./assets/app.css -o ./assets/app.build.css --minify
```

Then embed and register the **compiled** output:

```go
//go:embed assets
var appAssets embed.FS

asset.Register(
    asset.CSS("app", appAssets, "assets/app.build.css"),
)
```

### Notes for plugin authors

- **Don't ship a pre‑built Tailwind file from a plugin** unless you have to.
  Tailwind output is specific to each application's class usage. Instead, ship
  the **raw** CSS and tell users to add your files to their `content` array so
  their build picks up your classes.
- The exception: if your plugin uses utility classes the host app's build would
  never see (e.g. classes only present in compiled Go strings the user can't
  glob), compile and register a Tailwind stylesheet in the plugin instead.

## Reference

| Function | Purpose |
| --- | --- |
| `asset.CSS(id, fsys, path)` | Register a served stylesheet |
| `asset.CSSURL(id, url)` | Register an external stylesheet (linked only) |
| `asset.JS(id, fsys, path)` | Register a served script |
| `asset.JSURL(id, url)` | Register an external script (linked only) |
| `.Package(name)` | Namespace the asset (plugins) |
| `.Module()` / `.Defer()` | `type="module"` / `defer` on a script |
| `.Theme(name)` / `.DefaultTheme()` | Register a client-switchable CSS theme |
| `.LoadedOnRequest()` | Don't auto‑inject; load on demand |
| `.Attr(k, v)` | Extra tag attribute (`integrity`, `crossorigin`, …) |
| `asset.Register(...)` | Add assets to the registry |
| `asset.RegisterCSSVariables(map)` | Expose `:root` CSS variables |
| `asset.Favicon(fsys, path)` / `asset.FaviconURL(url)` | Register a favicon |
| `asset.StyleHref(id, pkg...)` / `asset.ScriptSrc(id, pkg...)` | Served URL of an asset |
