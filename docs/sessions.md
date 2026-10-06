# Sessions and signing out

Iridium keeps a signed-in user's session in a cookie, signed with `AppKey` and
encrypted with `AppEncryptionKey`. Nothing is stored on the server, so Iridium
needs no database table, cache or other service for sessions.

`ctx.LoginUser` writes the cookie with an expiry of `SessionMaxAge` (8 hours by
default). Every request checks that expiry and that the user still exists.
Signing in itself, its limits on failed attempts and password hashing are in
[authentication.md](authentication.md).

The cookie is marked `Secure`, so the browser only sends it over HTTPS, unless
`AppEnv` is a development value (`development`, `dev`, `local` or `test`). An
unset `AppEnv` runs with production settings; set it for local work:

```go
cfg := config.NewIridiumConfig()
cfg.AppEnv = "development" // local work only; leave unset in production
```

`CookieSecure` overrides the choice either way. Chromium and Firefox accept a
`Secure` cookie from `http://localhost`, so signing in locally works there
without `AppEnv`; Safari refuses it, so it can't sign in over plain HTTP unless
`AppEnv` is a development value.

## What signing out does

`ctx.LogoutUser` clears the session cookie in the browser that signs out. It
does not revoke the session itself: a copy of the cookie taken before signing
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
