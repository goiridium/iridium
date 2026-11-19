# Asset management

Iridium has a shared asset system that lets your application — or a third‑party
plugin — register CSS and JavaScript files (and a favicon) that Iridium then
**serves** and **injects into the `<head>`** of every page, with the
Content‑Security‑Policy nonce applied for you (see
[Content Security Policy](#content-security-policy) for when there is one).

This is how you ship the JS/CSS your custom `templ` components need, a favicon,
or a compiled Tailwind stylesheet.

## Mental model

**Iridium has no copy step.** Go embeds your assets at compile time, so you
register an `fs.FS` (normally a `//go:embed`) and Iridium serves the bytes
straight from it. Your whole app — core, plugins, your assets — still ships as
a **single binary**.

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

    "github.com/goiridium/iridium/config"
    "github.com/goiridium/iridium/core/asset"
    "github.com/goiridium/iridium/core/iridium"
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

    cfg := config.New()
    cfg.AppKey = os.Getenv("APP_KEY")
    cfg.AppEncryptionKey = os.Getenv("APP_ENCRYPTION_KEY")
    cfg.AppEnv, _ = config.ParseEnv(os.Getenv("APP_ENV")) // "development" for local work; unset in production

    mux := http.NewServeMux()
    app := iridium.NewApp(cfg).RegisterPanels(/* ... */)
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
- It's linked into every page's `<head>` automatically, as
  `/static/registered/app/custom-stylesheet.css?v=<hash>`. The version is a
  hash of the file's content taken at registration, so a new build of the file
  gets a new URL and browsers never keep an old copy. A request with the
  current version is cached for a year (`immutable`); the plain path still
  works and is cached for an hour in production.

### From a URL / CDN

External stylesheets are linked but **not** served or embedded by Iridium:

```go
asset.Register(
    asset.CSSURL("fontawesome", "https://cdn.example.com/fa.css"),
)
```

> In `CSPMode`, external origins must be allowed by the policy. See [CSP](#content-security-policy) below.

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
ctx.Trigger("iridium:theme", map[string]string{
    "theme": "default",
})
```

The choice is stored in `localStorage` under `iridium-theme`. It remains
separate from Iridium's light/dark preference, so every theme can continue to
provide its own `:root` and `.dark` variables.

The browser downloads only the theme it shows. The theme link has no `href` in
the page's markup; a small script right after it, carrying the page's CSP
nonce, gives it the saved theme, or the default when nothing is saved. Other
themes download when the user switches to them. The link asks to hold the first
paint (`blocking="render"`) until its stylesheet loads, so the page doesn't
flash Iridium's built-in theme first. A browser that doesn't support that
attribute may show the built-in theme until the chosen one arrives.

The light/dark preference follows the operating system's colour scheme until
the user picks one with the theme switcher, which stores it under `theme`. A
script at the top of the page's head applies it before the page paints.

An HTMX response can change the theme using the same allowlisted client path:

```go
ctx.Trigger("iridium:theme", map[string]string{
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
URL of a registered asset, with its `?v=` content version (empty string if it
isn't registered). The version is a query, so `path.Dir` of the URL is still the
package folder, and a module script can load sibling files relative to
`import.meta.url`.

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

### Alpine components in live and refreshed markup

Live form updates and live table refreshes morph the new markup onto the page:
an element that is in both renders is kept and only its attributes change, so
an Alpine component keeps its state and an input keeps its focus and typed
text. For a custom field view or any component in such markup:

- Render the same `x-data` on an element every time. Alpine sets a component
  up once, so changing `x-data` on an element it already has (from one
  component to another) leaves the old data in place.
- An element that gains or loses `x-data` between renders is replaced rather
  than morphed, and loses focus and typed text. When a component is only
  sometimes needed, keep `x-data` on both renders: an empty `x-data`, or the
  same component doing nothing when it isn't needed.

## Content Security Policy

Iridium sends no Content-Security-Policy by itself. The policy, and the
per-request nonce every page needs in `CSPMode`, come from
`middleware.SecurityHeadersCSP`, which you mount on the panel:

```go
panel.New(mux).
    Middleware(
        middleware.Recovery,
        middleware.SecurityHeadersCSP, // instead of SecurityHeaders
        middleware.CSRF,
    )
```

**`CSPMode` needs `SecurityHeadersCSP`.** Without it there is no nonce:
the page's scripts render `nonce=""`, no element gets `hx-nonce`, and htmx's
CSP extension refuses to run anything, so every htmx interaction in the panel
does nothing. With `CSPMode` off the middleware sends only the other security
headers (the same as `SecurityHeaders`), since the regular Alpine build
evaluates expressions a policy without `'unsafe-eval'` refuses.

The policy it sends in `CSPMode`:

```
default-src 'self'; script-src 'self' 'nonce-…'; connect-src 'self';
style-src 'self' 'nonce-…'; style-src-attr 'unsafe-inline'; img-src 'self' data:;
font-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'self';
object-src 'none';
```

- **Registered assets are handled for you.** Every `<link>`/`<script>` the asset
  system injects gets the request nonce automatically and is served from your
  own origin, so it satisfies the policy. So do the `<style>` block from
  `RegisterCSSVariables` and any `<script>` or `<style>` tag in
  `config.RootTags`.
- **Inline scripts and styles inside your own templ components are not
  automatic.** Attach the nonce yourself or they are blocked:

  ```templ
  import "github.com/goiridium/iridium/core/security/csp"

  templ MyWidget() {
      <script nonce={ csp.Nonce(ctx) }>
          /* ... */
      </script>
  }
  ```

  Prefer registering a real `.js` file via `asset.JS(...)` over inline scripts.
- **External origins** (CDN `CSSURL`/`JSURL`) must be added to the policy's
  `script-src` / `style-src`; write your own middleware for that.
  Self-hosting via `asset.CSS`/`asset.JS` avoids this.
- **Scripts in swapped HTML.** htmx 4 re-creates every `<script>` in the HTML it
  swaps in. The policy has no `'strict-dynamic'`, so such a script runs only
  if it comes from your own origin or carries the page nonce; a script from
  another site never does. Don't serve user uploads as JavaScript from your
  own origin.
- **Style attributes** (`style="…"`) are allowed: Iridium's views and
  ApexCharts set them. An app that wants a stricter `style-src` can send its
  own policy.

### What `CSPMode` changes in the browser

`CSPMode` loads Alpine's CSP build and htmx's CSP extension:

- **Alpine expressions** in your views and in `Attributes(...)` maps still
  work, but the CSP build parses them itself and refuses some constructs:
  template literals (`` `${x}px` ``), globals (`Object`, `window`, `document`,
  `JSON`, `console`), `new`, arrow functions and function declarations, `?.`
  and `??`, assigning to a property (`x-model="filters.name"`, `obj.x = 1`;
  assigning a plain variable such as `open = true` is fine), and string
  escapes other than `\n \t \r \\` and the quote. Put anything more complex in a component
  registered with `Alpine.data(...)` from a registered script, and call its
  methods from the expression. JSON in an expression must not use unicode
  escapes; build it with `csp.AlpineJSON`.
- **htmx attributes** (`hx-*`, `data-hx-*` and Alpine-bound `:hx-*`) are only
  honoured on elements that carry the page's `hx-nonce`. Iridium adds it to
  the attribute maps it renders (`csp.WithHTMXNonce`); add it yourself with
  `csp.HTMXNonceAttrs(ctx)` on hand-written elements. htmx's evaluated
  features (`hx-on`, `js:` values, filters) run through its nonce-gated safe
  evaluator.
- **Alpine directives in swapped HTML are not nonce-gated**: htmx checks the
  nonce of `hx-*` attributes only, and Alpine initialises whatever reaches the
  page. Never render untrusted HTML (`templ.Raw` of user content) into a
  response.
- **The CSRF token** travels in an `X-CSRF-Token` header that Iridium adds to
  htmx requests to your own origin only.
- **Notification toasts** are sanitised before they are shown: their buttons
  keep only `hx-post`, `hx-swap`, `hx-push-url`, `hx-target`, `hx-confirm`,
  `hx-confirm-title` and `hx-nonce`, and get the page's nonce. Anything else
  an app puts on a notification action's button (such as `hx-vals`,
  `hx-include` or `hx-indicator`) is dropped in the toast.

## Compiling your own Tailwind CSS

Iridium ships its framework styles as `iridium.css` and its built-in colour
tokens as `ir-theme.css`. If you want to use Tailwind utility classes in
**your** components, you build your own Tailwind file and register it — Iridium
does not run Tailwind for you.

Iridium is built with Tailwind v4, and this setup uses it too. Install the CLI:

```bash
npm install --save-dev tailwindcss @tailwindcss/cli
```

Tailwind v4 is configured in CSS: there is no `tailwind.config.js` and no
`content` array. It scans every file under the directory you run it from,
skipping the files git ignores, so your `.templ` files are found without any
configuration. Add an `@source` line, relative to the stylesheet, for files
outside that directory or ignored by git:

```css
/* assets/app.css */
@import "tailwindcss";

/* Iridium turns dark mode on with a class on <html>; follow it. */
@custom-variant dark (&:is(.dark *));

/* Name the Iridium colour tokens you use, so your classes follow the active
   theme. The full list is the @theme block in Iridium's static/iridium.css. */
@theme inline {
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-muted-foreground: var(--muted-foreground);
}

/* A plugin that asks you to compile its classes: */
/* @source "../vendor/example.com/blog"; */
```

Build it:

```bash
npx @tailwindcss/cli -i ./assets/app.css -o ./assets/app.build.css --minify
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
  your templates and tell users to add an `@source` line for your files so
  their build picks up your classes. A Go module lives outside the app's
  directory, in the module cache, so that line usually points at a vendored
  copy (`go mod vendor`).
- The exception: if your plugin uses utility classes the host app's build would
  never see (e.g. classes only present in compiled Go strings the user can't
  point a source at), compile and register a Tailwind stylesheet in the plugin
  instead.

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
