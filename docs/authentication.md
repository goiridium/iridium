# Signing in

`ctx.LoginUser(identifier, password)` looks the account up through your user
type's `GetByIdentifier`, checks the password against `GetPasswordHash`, and
writes the session cookie (see [sessions.md](sessions.md)). It answers:

- the user, when the password matches;
- `ErrInvalidCredentials` for an unknown identifier and for a wrong password
  alike, so the answer doesn't show which accounts exist;
- `ErrTooManyAttempts` when a sign-in limit below refuses the attempt, or the
  server is too busy checking passwords to take it in time.

Every call takes at least half a second, whatever the outcome, so its timing
shows as little as possible about the account.

`LoginUser` is two steps you can also call yourself:

- `ctx.CheckCredentials(identifier, password)` checks the password, limited and
  timed the same way, without signing anyone in;
- `ctx.LimitSignIn(identifier, check)` runs your own credential check under
  the same limits and timing: an `ErrInvalidCredentials` from `check` counts
  as a failure. Use it for any check guesses could be sent to;
- `ctx.StartUserSession(u)` signs `u` in on this browser, replacing whatever
  session it had, without checking a password. Call it once you have verified
  the user another way: a passkey, a sign-in link, a second factor, an account
  just created.

## Login throttling

Outside development, `LoginUser` counts failed sign-ins in memory and refuses
further ones once a limit is reached. A refused sign-in answers
`ErrTooManyAttempts` before any password is checked, the same way for accounts
that exist and ones that don't.

| Setting (`config.LoginThrottle`) | Default | Counts |
|---|---|---|
| `MaxFailures` | 5 | one identifier from one client address; a successful sign-in clears it |
| `MaxFailuresPerIdentifier` | 50 | one identifier from every address |
| `MaxFailuresPerAddress` | 100 | one client address, every identifier |
| `Window` | 15 minutes | how long a failure counts |
| `BlockDuration` | 15 minutes | how long a reached limit refuses sign-ins |
| `MaxEntries` | 10000 | identifiers, addresses and pairs tracked at once |
| `MaxSecondFactorFailures` | 5 | wrong second-factor codes for one account, from every address; a success clears it |
| `MaxResetRequests` | 3 | password reset requests for one identifier (each also counts against `MaxFailuresPerAddress`) |
| `MaxSignUpsPerAddress` | 5 | sign-ups submitted from one client address |

Refused password reset links also count, per client address, against
`MaxFailuresPerAddress` (kept apart from sign-in failures).

A sign-in counts from the moment it starts, so guesses sent together can't all
reach a password check before the first failure is counted. Identifiers are
compared trimmed and lower-cased.

The per-pair limit is the one a user who mistypes their password meets: it
refuses that identifier from that address only, so the account's owner can
still sign in from elsewhere. The per-identifier limit stops guessing one
account's password from many addresses; when it is reached, the account can't
sign in from anywhere until the block ends, so anyone able to send that many
failures can lock an account out for a while. Raise it, or turn it off, if that
matters more to you than the guessing it stops.

```go
cfg := config.NewIridiumConfig()
cfg.LoginThrottle = config.LoginThrottle{
	MaxFailures:              10,
	MaxFailuresPerIdentifier: -1, // a negative limit is off
}
// cfg.LoginThrottle.Disabled = true turns every failure limit off.
```

Throttling is off when `AppEnv` is a development value (`development`, `dev`,
`local`, `test`), so local work and tests are never locked out or made to wait;
that includes the cap on concurrent password checks below.

The counts live in the process's memory: they start over when the app restarts,
and each instance behind a load balancer counts on its own.

### Behind a reverse proxy

The client address is the request's direct peer. Behind a reverse proxy or a
load balancer, every request comes from the proxy, so all clients would share
one address and one `MaxFailuresPerAddress`: one client's failures would refuse
everyone. List the proxies in `TrustedProxies`; a request from one of them is
counted against the rightmost address in `X-Forwarded-For` that isn't itself a
trusted proxy. `X-Forwarded-For` from any other peer is ignored, since a client
can write whatever it likes there.

```go
cfg.TrustedProxies = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),     // the load balancers' network
	netip.MustParsePrefix("203.0.113.7/32"), // one proxy
}
```

An IPv6 client is counted by its /64, since a host usually has the whole /64.

## Concurrent password checks

A password check keeps a CPU busy for about a quarter of a second, so a flood
of sign-ins could take every CPU. `LoginUser` runs at most
`LoginThrottle.MaxConcurrentChecks` checks at once (by default `GOMAXPROCS`, the
number of CPUs Go uses); the others wait their turn, up to 10 seconds, then
answer `ErrTooManyAttempts`. A sign-in whose client disconnects stops waiting.
Unknown identifiers take their turn like known ones. This cap applies with
`Disabled` too, but not in development; a negative `MaxConcurrentChecks`
removes it.

## Password hashes

`HashPassword` hashes with bcrypt at cost 12. Hashes made at another cost (older
Iridium versions used 14) still verify, but a check against a cost-14 hash
takes about four times as long as one against an unknown account, so the
sign-in's timing can show that such an account exists. To move accounts to the
new cost, have your user type implement `user.PasswordHashUpdater`:

```go
func (u *User) UpdatePasswordHash(hash string) error {
	return db.Model(u).Update("password", hash).Error
}
```

After a successful sign-in with a hash of another cost, `LoginUser` hashes the
password at cost 12 and calls `UpdatePasswordHash` with it (a failure is logged,
and the sign-in still succeeds). Accounts that don't sign in keep their old
hash until their password is reset, so reset the passwords of dormant accounts
if their existence must not show. This also brings a hash made at a higher cost
on purpose down to 12.

## Sign-in pages

`core/page/example` has standalone pages for the usual sign-in flows. Each is a
builder: the defaults work as they are, and each step can be replaced with a
callback, so you rarely need to copy a page.

| Page | Path in the panel | Needs |
|---|---|---|
| `NewLoginPage()` (`UserLoginPage()`) | `/login` | nothing |
| `NewSignUpPage(register)` | `/sign-up` | `register` to create the account |
| `NewForgotPasswordPage(send)` | `/forgot-password` | `send` to deliver the link |
| `NewResetPasswordPage()` | `/reset-password/{token}` | `user.PasswordHashUpdater` on your user type, or a `Reset` callback |
| `NewTwoFactorPage()` | `/two-factor` | `user.TOTPUser` on your user type, or a `Verify` callback |

```go
p.StandalonePages(
	example.NewLoginPage().
		RedirectTo("/orders").
		Links(example.ForgotPasswordLink(), example.SignUpLink()),
	example.NewSignUpPage(func(ctx *ctxForm.FormSubmit[example.SignUp], in example.SignUp) (user.IUser, error) {
		hash, err := context.HashPassword(in.Password)
		if err != nil {
			return nil, err
		}
		u := &User{Name: in.Name, Email: in.Email, Password: hash}
		if err := db.Create(u).Error; err != nil {
			return nil, ctx.Halt("That email can't be used")
		}
		return u, nil
	}).Links(example.LoginLink()),
	example.NewForgotPasswordPage(func(ctx *ctxForm.FormSubmit[example.ForgotPassword], req example.ResetRequest) error {
		return mailer.Queue(req.User, "https://admin.example.com"+req.Path)
	}),
	example.NewResetPasswordPage(),
	example.NewTwoFactorPage(),
)
```

What each page lets you replace:

- **Login:** `Authenticate` (check the credentials and return the account;
  the default is `ctx.CheckCredentials`), `OnSuccess` (after signing in; the
  default goes to `RedirectTo`), `OnFailure` (a refused sign-in), and
  `TwoFactorPath`.
- **Sign-up:** `OnSuccess` (the default signs the new account in and goes to
  `RedirectTo`). When `register` returns no account and no error, because the
  account must confirm its email first, the page goes to the login page, which
  says the account was created.
- **Forgot password:** `FindUser` (the default is your user type's
  `GetByIdentifier`), `OnSent`, `ResetPath`, `TokenTTL`.
- **Reset password:** `Reset` (check the token and store the password),
  `OnSuccess`, `LoginPath`.
- **Two-factor:** `Verify` (check a code), `OnSuccess`, `RedirectTo`,
  `LoginPath`.

Every page also takes `Links(...)` (none on the login page by default, so it
never links to a page you don't serve) and `Below(component)`, which renders
under the submit button. The card they share is `example.AuthCard`; titles,
labels and link labels are translation keys (`auth.*`), and text that isn't a
key is shown as it is.

### Security defaults

Outside development (where every limit is off, as for sign-ins), the pages
start with these protections, and replacing a step keeps them:

| Page | Limit | Also |
|---|---|---|
| Login | the sign-in limits above, also around a replaced `Authenticate` (`ctx.LimitSignIn`) | at least half a second per answer |
| Sign-up | `MaxSignUpsPerAddress` | password at least 8 characters, at most 1024 |
| Forgot password | `MaxResetRequests` per email, `MaxFailuresPerAddress` per address | the same answer, after at least 750 ms, for unknown emails and failed sends |
| Reset password | `MaxFailuresPerAddress` refused links per address | `Referrer-Policy: no-referrer`; tokens expire in an hour and work once |
| Two-factor | `MaxSecondFactorFailures` per account | each code accepted once; the pending sign-in lasts 5 minutes |

Every sign-in page is sent with `Cache-Control: no-store`. The limits are
counted in memory, per process, like the sign-in limits; behind a load
balancer each instance counts on its own.

A callback that returns `ctx.Halt(message)` shows that message to the user.
Any other error is logged and the user sees a general message, so a database
error never reaches them. A page that finishes by loading another page says
what happened there (`/login?status=password-reset`), since a toast sent just
before a full-page redirect would be lost; only the statuses the pages define
show anything.

The sign-up form checks that the name and email are given, the email looks
like one, the password has at least `example.MinPasswordLength` (8)
characters, and the confirmation matches. Each address may submit `MaxSignUpsPerAddress` sign-ups per window; put
sign-up behind your own checks too (a CAPTCHA, an invitation) if bots creating
accounts from many addresses matter to you. Telling a user that an email is taken shows that the account exists; say
it only if that's acceptable for your app.

### Two-factor sign-in

When your user type implements `user.TwoFactorUser` and an account reports
`TwoFactorEnabled()`, the login page doesn't sign it in after its password.
It calls `ctx.BeginTwoFactor(u)`, which stores the pending sign-in in the
session cookie without a `user_id` (so `RequireUserAccount` still refuses it),
and sends the browser to the two-factor page. That page calls
`ctx.CompleteTwoFactor(verify)`, which signs the account in when `verify`
accepts the code. The pending sign-in lasts `context.TwoFactorTimeout` (5
minutes); after that the page sends the user back to the login page.

Wrong codes are limited per account, from every address
(`MaxSecondFactorFailures`, 5 in `Window`). By default the page checks
authenticator app codes against `GetTOTPSecret()` (`user.TOTPUser`), accepting
the code of the current 30-second window and the ones either side. Set up an
account's secret with `core/auth/totp`:

```go
secret, _ := totp.GenerateSecret()
uri := totp.URI("Acme Admin", u.Email, secret) // show as a QR code
// Store the secret once the user has typed a code that totp.Validate accepts.
```

A code stays valid for its whole window, so the page accepts each one once: a
code at or below the last one the account used is refused. It remembers in
memory, per process; implement `user.TOTPCounterStore`
(`LastTOTPCounter`, `SetLastTOTPCounter`) to keep the counter with the
account, across restarts and instances. With your own `Verify` callback (for
recovery codes, or codes sent by email), use `totp.Match` and a
`totp.ReplayGuard` or your own store to do the same.

### Password reset

The forgot password page makes a token with `passwordreset.NewToken` and calls
your `send` callback with a `ResetRequest`: the account, the token and the
reset page's path (`/admin/reset-password/<token>`). Prefix the path with your
app's public origin from your own configuration; never build it from the
request's `Host` header, which the client chooses.

The page answers the same way, after at least 750 ms, whether or not an
account has the email, and it calls `send` only for one that does. A failing
`send` is logged and answered the same way too, since only an existing account
reaches it. Queue the
email in `send` rather than sending it while the user waits, or a slow send
shows that the account exists. Requests are limited by `MaxResetRequests` per
email and `MaxFailuresPerAddress` per address.

A token is signed with a key derived from `AppKey`, expires after an hour (or
`TokenTTL`), and is bound to the account's password hash: once the password
changes, every link sent before stops working, so each link resets once.
Nothing is stored on the server. Rotating `AppKey` ends every outstanding link.

### Passkeys

Iridium doesn't verify passkeys (WebAuthn) itself yet. An app can add them
with a WebAuthn library such as `github.com/go-webauthn/webauthn`:

1. Render a "Sign in with a passkey" button under the login form with
   `NewLoginPage().Below(passkeyButton())`. Its script (served as an asset,
   with a nonce in CSP mode) asks your server for a challenge, calls
   `navigator.credentials.get`, and posts the result back.
2. Serve the two routes with `CustomRoutes` on the login page or your own
   handlers: one that begins the login and keeps the challenge (in a
   short-lived signed cookie), one that finishes it.
3. When the library accepts the assertion, call `ctx.StartUserSession(u)` and
   redirect. Add a passkey from a page behind `RequireUserAccount` the same
   way, storing the credential with the account.

