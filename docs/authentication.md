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

A sign-in counts from the moment it starts, so guesses sent together can't all
reach a password check before the first failure is counted. Identifiers are
compared trimmed and lower-cased.

The per-pair limit is the one a user who mistypes their password meets: it
refuses that identifier from that address only, so the account's owner can
still sign in from elsewhere. The per-identifier limit stops guessing one
account's password from many addresses; when it is reached, the account can't
sign in from anywhere until the block ends, so anyone able to send 50 failures
(from 10 addresses, at the per-pair limit of 5) can lock an account out for 15
minutes. 50 is well within NIST SP 800-63B's limit of 100 consecutive failures.
Raise it, or turn it off, if lockouts matter more to you than the guessing it
stops.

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
