# Sessions and signing out

Iridium keeps a signed-in user's session in a cookie, signed with `AppKey` and
encrypted with `AppEncryptionKey`. Nothing is stored on the server, so Iridium
needs no database table, cache or other service for sessions.

`ctx.LoginUser` writes the cookie with an expiry of `SessionMaxAge` (8 hours by
default). Every request checks that expiry and that the user still exists.
Signing in itself, its limits on failed attempts and password hashing are in
[authentication.md](authentication.md).

The cookie is marked `Secure`, so the browser only sends it over HTTPS, unless
`AppEnv` is `config.EnvDevelopment` or `config.EnvTest`. An unset `AppEnv`
(`config.EnvProduction`) runs with production settings; set it for local work:

```go
cfg := config.NewIridiumConfig()
cfg.AppEnv = config.EnvDevelopment // local work only; leave unset in production
```

`CookieSecure` overrides the choice either way. Chromium and Firefox accept a
`Secure` cookie from `http://localhost`, so signing in locally works there
without `AppEnv`; Safari refuses it, so it can't sign in over plain HTTP unless
`AppEnv` is `config.EnvDevelopment`.

## Several apps on one host

Iridium's cookies are named `ir-session` (the session), `ir-csrf` (the CSRF
token) and `ir-anon-id` (a visitor who isn't signed in). Browsers keep cookies
per host name, not per port, so two Iridium apps opened on one host
(`127.0.0.1:3000` and `127.0.0.1:4000`) overwrite each other's cookies:
signing in to one signs you out of the other. Give each app a `CookiePrefix`
of its own:

```go
cfg.CookiePrefix = "billing-" // billing-session, billing-csrf, billing-anon-id
```

The prefix takes letters, digits, `-`, `_` and `.`. Changing it signs everyone
out, since the browser's existing cookies no longer carry the app's names.

## Rolling sessions

By default a session has the fixed lifetime it was issued with: a user is signed
out `SessionMaxAge` after signing in, however active they are. To keep an
active user signed in, add `middleware.RefreshSession` after
`RequireUserAccount`:

```go
cfg.SessionMaxAge = time.Hour // how long a session lasts without activity
p.AuthMiddleware(
	middleware.RequireUserAccount,
	middleware.RefreshSession(middleware.RefreshOptions{}),
)
```

A request that arrives with half or less of the window left renews the cookie
for another window, so an idle user is signed out after an hour and a working
one is not. Only a session `RequireUserAccount` accepted is renewed; an expired
one is never revived.

Rolling is a trade-off: a copied cookie that keeps being used keeps working. So
`RefreshOptions.AbsoluteMax` limits the session in total, counted from signing
in, and defaults to 24 hours. Renewal stops at that limit and the session then
expires normally. Set `middleware.NoAbsoluteMax` to let a session refresh for as
long as it is used at least once per window; only do that where a stolen cookie
is an acceptable risk.

| Option | Default | Meaning |
| --- | --- | --- |
| `Window` | `SessionMaxAge` | Idle lifetime of a refreshed session. |
| `AbsoluteMax` | 24 hours | Longest total lifetime from sign-in; `NoAbsoluteMax` removes it. |

Requests that don't pass through the middleware, such as an open SSE stream,
don't refresh the session.

## Open pages and the live stream

A page's SSE stream (notifications and live refreshes) stays open as long as
the tab does. The panel's middleware checks it when it opens and again every
minute (`sse.RecheckInterval`). Once the stream's session has expired, its user
no longer exists or the panel's middleware refuses it, the page opens a new
stream with the cookies the browser has then and refreshes what it shows, which
sends a page that is no longer signed in to the sign-in page. The check uses
the cookie the stream opened with, so signing out in one tab doesn't end
another tab's stream: that tab reconnects as signed out when it is next shown
after being hidden, or once that cookie expires.

## What signing out does

`ctx.LogoutUser` clears the session cookie in the browser that signs out, and
replaces the CSRF token and the anonymous ID (`ir-anon-id`) on the next
request, as signing in does. It does not revoke the session itself: a copy of the cookie taken before signing
out (from another device, a backup, or a stolen browser profile) keeps working
until it expires.

It also asks the page to clear what the panel saved in that browser for the
user (each table's search, filters and sorts), through an `HX-Trigger`
header. Only an htmx request acts on that header, so sign out with an htmx
request (`hx-post`); a plain form post or link leaves the saved table states
for the next person on the browser, unless your signed-out page removes the
`iridium:table-state:` keys from `localStorage` itself.

To limit that without adding storage:

- Shorten the session lifetime with `SessionMaxAge`. A copied cookie is only
  good until the expiry it was issued with.
- Rotate `AppKey` to sign every user out at once, for example after a
  suspected leak. Every existing session cookie stops verifying, so all users
  sign in again. `AppKey` signs Iridium's other cookies too: anonymous
  sessions start over, open forms must be reloaded, and notification action
  buttons already sent stop working.

```go
cfg := config.NewIridiumConfig()
cfg.SessionMaxAge = 2 * time.Hour
```

After logout, the browser returns to the current panel’s login page. The logout
action’s POST URL is never used as a navigation destination.
