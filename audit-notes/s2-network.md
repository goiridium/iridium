# Section 2 notes: network, sessions, auth, notifications

Branch `audit/s2-network`, based on `audit/hardening` @ `905266b` (section 1 complete). Implementer notes; the
reviewer's verdicts and suspects are in the pair's `review.md` (`audit-notes/pair/sec2/review.md` when the lead copies
it in) and answered under Review below. Items pulled in from other sections keep a note of where they came from.

## Files read
| File | Status | Note |
|---|---|---|
| core/action/actions/action_resolvable.go | Full | Callback, Can, ModalForm, Hidden/Disabled, Copy |
| core/action/actions/action_resolvers.go | Full | context factories for every action kind |
| core/action/actions/action_routing.go, interfaces.go, modal.go, action_concrete.go | Full | |
| core/action/actions/menu_action_resolvable.go, menu_action_resolvers.go, menu_action_concrete.go | Full | |
| core/action/traits/actionable.go | Full | |
| bootstrap/registry.go | Partial | RegisterAction, action context factories, ResolveStaticView |
| core/form/form_resolvable.go | Partial | NewFormResolvable, NewModalFormRegisterable, SetSlug, RegisterRoutes |
| core/form/form_net.go | Partial | RegisterRoutes, RunRoute, RunLiveCallback |
| core/form/form_resolvers.go | Partial | the record-change broadcast after a save |
| core/table/table_definition.go | Partial | Click/DoubleClick modal forms |
| core/table/table_resolvers.go | Partial | ResolveBulkActions, ResolveHeaderActions |
| core/table/action/table_actions.go, core/page/page_actions.go | Full | |
| core/context/ctxTable/*.go, ctxAction/action.go, ctxPanel/*.go | Full | |
| core/blocks/button_resolvable.go, button_resolvers.go; core/tools/resolver.go | Partial / Full | Hidden/Disabled resolution |
| network/wrapper/*.go | Full | |
| network/routes/routes.go, route.go | Full | |
| core/driver/gormdriver/driver.go | Full | |
| core/driver/slicedriver/driver.go | Partial | Delete, idAssigned, WithGlobalQuery |
| core/driver/drivertest/suite.go | Partial | structure, CRUD and Delete cases |
| core/interfaces.go | Full | |
| core/context/context.go, cookie.go, session/session.go | Full | |
| core/auth/user/user.go, user_resolver.go | Full | |
| network/middleware/require_authentication.go, csrf.go, error_pages.go, remove_trailing_slash.go, headers.go, panic_catch.go | Full | |
| network/sse/sse.go | Full | |
| core/panel/panel_resolvable.go | Partial | middleware tiers, generateStack, registerSSE, authorizeSSE |
| config/config.go | Partial | keys, cookies, SetIridiumConfig, GetBase64Keys |
| core/notification/notification.go | Partial | New, Send, Notify, NotifyTo |
| cmd/iridium/templates/admin_panel.go, cmd/iridium/cmd/create-project.go | Full | |
| static/js/iridium.core.js | Partial | htmx:response:error handler (the toast for an error response) |
| Section 2 file list (`pair/sec2/files.txt`) | Full (reviewer) | the reviewer read every file in the list; see its SEARCH line |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S2-1 | P1 (security) | core/action/actions/action_resolvable.go `Callback`, `ModalForm` | (From sec3 SC-12, with owner decision Q5.) An action's `Can` guarded only its callback route. The routes `ModalForm` registers (the form's fill, refresh, live, action and upload routes and its fields' own actions) never consulted it: a user the action refused could open the modal form, submit it and have the form's Action run ("Refund" with an amount, "Change role" on a row). `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` refused nothing. Every route an action registers now builds the action's context from the request and answers 403 `errors.forbidden` when `Can` refuses or the button is hidden or disabled for that request; a row action's check sees the route's record, a bulk action's HiddenFn gets the table context its button renders with. | FIXED 9089ffc5 |
| S2-2 | P1 (data loss) | core/driver/gormdriver/driver.go `Delete`; core/action/actions bulk callback | (From sec5 SC-1.) `GormDriver.Delete` with no models, or with a model whose ID is zero, on a driver scoped by `WithGlobalQuery` (a tenant) deleted every row in the scope and returned nil: GORM adds no key condition for zero keys and the scope's WHERE stopped it refusing an unconditional delete. A nil model panicked. `Delete` now builds the key condition itself and refuses (error, nothing deleted) a keyless model or a call with no model; the slice driver follows the same contract; the shared suite (`drivertest`) checks both drivers unscoped and scoped (`RunScopedSuite`). The bulk action callback, the natural caller with an empty selection, now answers 400 when no row is selected. `Update` and `Upsert` checked: `Update` uses an explicit `pk = ?` per model (a zero ID matches nothing and errors), `Upsert` inserts. | FIXED 8bf94191, 8982a65b |
| S2-3 | P2 (security) | core/context/context.go `User`, session/session.go `User` | (SC-1.) Only `RequireUserAccount` checked a session's `expires_at`; `ctx.User()`/`UserPtr()`/`session.FromCtx(ctx).User()` accepted any cookie the store could decode (30 days). The SSE stream registers under `ctx.UserPtr()`, so an expired session kept receiving that user's targeted events (toasts with actions) although every page refused it. One check, `user.SessionUser` (expiry, user ID, lookup), is now used by all three. | FIXED e0e977db |
| S2-4 | P2 (security) | core/auth/user/session.go (was network/middleware/require_authentication.go) | (SC-4.) A `GetByID` that returns `(nil, nil)`, a typed nil, a zero value (GORM `Find`) or another user for a deleted account passed `RequireUserAccount` as signed in. `SessionUser` now requires a non-nil user whose `GetID()` is the session's user ID. | FIXED 31eb9db2 |
| S2-5 | P2 (security) | config/config.go `SetIridiumConfig` | (From sec5 SC-5.) `AppKey`, the HMAC key signing every session cookie, was accepted at any length (1, 8, 16 bytes) and not checked as base64 until later. The app now refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32 (the form-state cipher already refused other lengths, with "Form state is unavailable. Contact an administrator."), with a message saying how to generate them. Docs (`config.go` field comments) and every fixture in the repo already use compliant keys; the scaffold writes no config. | FIXED 9d6a15de |
| S2-6 | P2 (security, open redirect) | network/middleware/remove_trailing_slash.go | (SC-7.) In front of the mux, `GET //evil.example/` was answered `301 Location: //evil.example` (also via `/%2F…` and `/\…`). The target is now the escaped path with leading slashes and backslashes collapsed into one. | FIXED 3c169d7e |
| S2-7 | P3 (security) | core/context/cookie.go, network/middleware/csrf.go, require_authentication.go | (SC-3.) `CookiePath`/`CookieDomain` applied only when the CSRF cookie was set; its deletion at login/logout used `Path=/`, so with either set the token that should rotate survived. The auth session, anonymous ID and stale-cookie clearing ignored both. `config.CookieOptions` now builds every Iridium cookie. | FIXED 6e8e36f7 |
| S2-8 | P1 | network/middleware/error_pages.go | (SC-6.) `ErrorPages` buffered every response behind a writer without `Flush`: in the scaffold's root tier the SSE stream answered 500 (live notifications never connected), downloads sat in memory, an error's own headers (Allow, Retry-After, cookies, HX-Trigger) were dropped, and an HTMX error went out over SSE to every tab of the user with an empty response (two toasts, one in unrelated tabs, none without SSE). The writer now decides at `WriteHeader`: replaced errors are held, everything else is written through (Flush, Unwrap). Error pages keep the error's headers except body ones. An HTMX error is answered in the response (the client toasts its body): a 4xx keeps its own plain-text message, a 5xx gets the translated description. | FIXED 02e737a0 |
| S2-9 | P2 (security, disclosure) | network/sse/sse.go, core/form/form_resolvers.go | (SC-13.) One broker serves every panel and untargeted broadcasts reach every authorized stream: a form that warns on record changes broadcast its FEID and record ID (and any advisory title/message/URL) on each save to users of every other panel (a customer portal next to the admin panel). Streams now record their panel; `Broker.ForPanel(path)` scopes what is sent through it; the form's record-change warning goes through the form's panel. App broadcasts without a panel still reach all panels (documented on `ForPanel`); `NoAuth` stays process-wide (documented). | FIXED da1d02f3 |
| S2-10 | P2 | cmd/iridium/templates/admin_panel.go | (Found fixing SC-6, part of SC-8.) The `iridium init` scaffold named `middleware.SetPanel`, which does not exist: a generated project did not compile. Removed (the panel puts itself on the request); a test checks every middleware the template names exists. | FIXED 149a338f |
| S2-11 | P3 (security) | network/middleware/headers.go | (SC-8.) Production HSTS was always `max-age=31536000; includeSubDomains; preload`: subdomains and preload are the app owner's decision. Default `max-age=31536000`; `config.StrictTransportSecurity` sets the whole value. | FIXED 5b9b2e32 |
| S2-12 | P2 (security, clickjacking) | network/middleware/headers.go | (SC-8.) The only middleware sending X-Frame-Options/nosniff/referrer/opener/HSTS also sends a CSP whose script-src stops the regular Alpine build, so a panel outside CSPMode (the default) had no frame protection. New `middleware.SecurityHeaders` sends them without a CSP; `SecurityHeadersMiddleware` is unchanged apart from sharing the code. | FIXED 4ecd8899 |
| S2-13 | P2 (security) | core/context/cookie.go `LoginUser` | (SC-2.) No login throttling (`ErrTooManyAttempts` is declared, never used), and every attempt costs a bcrypt comparison at cost 14 (about a CPU-second), so unauthenticated login posts are a CPU-exhaustion lever and guessing is unlimited. The example limiter counts every request through the login page (page load, live, submit) and keys on `RemoteAddr` (one bucket behind a proxy). | INPUT (below) |

## Regression verification
| ID | Test | Old-code failure |
|---|---|---|
| S2-1 | core/action/actions `TestActionCanGuardsEveryModalFormRoute`, `TestHiddenOrDisabledActionRefusesItsRoutes`, `TestModalFormFieldActionsAnswerToTheActionsCan`, `TestRowActionModalFormChecksCanAgainstTheRecord`, `TestBulkActionHiddenFnRefusesItsCallback`, `TestHiddenMenuActionRefusesItsCallback` (`TestTableClickModalFormStillOpens` guards the allowed path) | `GET /refund/modal/form for a user Can refuses: status 200`; `submit for a user Can refuses: status 200, form Action ran 1 time(s)`; `Hidden: POST callback route: status 200, callback ran true`; `POST /refund/modal/actions/search/Name ...: status 204`; `open the modal for a record Can refuses: status 200`; `hidden=true: status 200, callback ran true` |
| S2-2 | core/driver/drivertest `RunScopedSuite` (`TestGormDriver_ScopedSuite_SQLite`, `TestArrayDriver_ScopedSuite`) and `DeleteWithoutKeys` in `RunBehaviouralSuite`; core/action/actions `TestBulkActionRefusesAnEmptySelection` | GORM scoped: `delete of no models removed 3 of 4 records` (err nil), `delete of a model without an ID removed 3 of 4 records`; `only nil models`: `panic: reflect: call of reflect.Value.Field on zero Value`; slice: `a saved model and one without an ID ... removed 1 of 4 records` with no error; bulk: `bulk action with ids []: status 200, callback ran true` |
| S2-3 | core/context `TestUserChecksTheSessionExpiry`; core/context/session `TestSessionUserChecksTheSessionExpiry`; network/sse `TestStreamOfAnExpiredSessionGetsNoUserEvents` | `expired: User() = (&{7 someone@example.com }, true), want signed in: false` (and `no expiry`); `User() = (&{7}, true)`; `the expired session's stream received its user's event: data: {"type":"notify","payload":"for user 7"}` |
| S2-4 | network/middleware `TestRequireUserAccountRefusesASessionWhoseUserIsGone` | all four cases: `protected route reached: true, status 200, Location ""` |
| S2-5 | config `TestSetIridiumConfigRefusesAShortAppKey`, `TestSetIridiumConfigRefusesAnEncryptionKeyOfTheWrongSize` | `AppKey of 1|8|16|31 bytes: panic <nil>`; `an AppKey that is not base64 was accepted`; encryption key: `panic form-state configuration is invalid: Form state is unavailable. Contact an administrator.` |
| S2-6 | network/middleware `TestRemoveTrailingSlashRedirectsStayOnSite` | `//evil.example/`: `Location "//evil.example"`; `/%2Fevil.example/`: `"//evil.example"`; `/\evil.example/`: `"/\\evil.example"` |
| S2-7 | network/middleware `TestCookiesAreSetAndDeletedWithTheConfiguredPathAndDomain` | `CSRF token rotated at login: Path="/" Domain="", want the configured /admin and example.test` (and the other 7 cookies) |
| S2-8 | network/middleware `TestScaffoldPanelMiddlewareStreamsSSE`, `TestErrorPagesWritesSuccessfulResponsesThrough`, `TestErrorPagesKeepsTheErrorsHeaders`, `TestErrorPagesAnswersHTMXErrorsInTheResponse`; e2e `notifications.spec.ts:387` now through `htmx.ajax` | `SSE handshake: status 500, Content-Type "text/html; charset=utf-8"`; `the handler behind ErrorPages cannot flush`; `the error's headers were dropped: map[Content-Type:[text/html; charset=utf-8]]`; `status 409, body ""` + `the error was also sent over SSE (1 message(s) queued for the user's tabs)` |
| S2-9 | core/form `TestRecordChangeReachesOnlyTheFormsPanel` (real streams in /admin and /portal); network/sse `TestForPanelScopesMessagesToThePanelsStreams` (new API, cannot compile on the old code) | `the portal's stream received the admin panel's record change: data: {"type":"record-changed-customer-form",...}` |
| S2-10 | cmd/iridium/templates `TestAdminPanelTemplateNamesExistingMiddleware` | `the scaffold uses middleware.SetPanel, which network/middleware does not define` |
| S2-11 | network/middleware `TestProductionHSTSLeavesSubdomainsAndPreloadToTheApp` | `default Strict-Transport-Security = "max-age=31536000; includeSubDomains; preload", want max-age=31536000 only` |
| S2-12 | network/middleware `TestSecurityHeadersWithoutACSP` | new API: cannot compile on the old code (the capability did not exist) |

## Review
- RV-1 (9089ffc5) OK, note: every modal request (live updates, select searches) now builds the action's context, one
  extra `FindByID` per request for a row action. Accepted: the check has to see the record.
- RV-2 (8bf94191) OK, note: a composite-key model without an `id` column has no `PrioritizedPrimaryField`, so its
  `Delete` now errors ("has no primary key"). `core.Model` is single-ID and `FindByID`/`Update` never supported
  composite keys either; ACCEPTED, noted here.
- RV-3, RV-4, RV-8 OK.
- RV-5 (e0e977db) OK, INPUT: a session cookie copied before logout stays valid until `expires_at` (stateless cookie
  store). See INPUT.
- RV-6 (31eb9db2) OK, note: `user_id` 0 is still accepted; to refuse it in `SessionUser` (P3, with the P3 batch).
- RV-7 (9d6a15de) OK, note: a short `AppKey` now stops an existing deployment from starting. Listed under Breaking changes.
- RV-9 (6e8e36f7) OK, note: with a non-"/" `CookiePath`, the session cookie an app wrote with `Path=/` before upgrading
  survives the first logout after it. Migration line added under Breaking changes.
- RV-10 (02e737a0) OK, note: the capture writer has `Unwrap` but no `Hijacker`, as before (`http.ResponseController`
  reaches the underlying writer through `Unwrap`). ACCEPTED.
- Side finds from fixing SC-6: `bootstrap.ResolveStaticView` panics on a nil registry when no view was ever registered
  (already sec5 SC-9); the scaffold's `SetPanel` became S2-10.

## Breaking changes
| Change | Migration |
|---|---|
| An action's `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` now refuse its routes (callback, modal form and the form's field actions) with 403 for the requests they apply to, and `Can` now guards the modal form's routes too (owner decision Q5). | None unless something posted to a hidden or disabled action on purpose (a script, or a shortcut on a hidden button): keep the action visible and guard it with `Can`, or give that logic its own route. |
| `IDriver.Delete` returns an error, deleting nothing, when a model has no ID or when it is given no (non-nil) model; the slice driver used to skip keyless models and accept an empty list. | Skip the call when there is nothing to delete; check the error. |
| A bulk action's callback route answers 400 (`errors.bad_request`) when the request selects no row. | None; the table only offers bulk actions for a selection. |
| `ctx.User()`, `ctx.UserPtr()` and `session.FromCtx(ctx).User()` return no user for a session past its expiry, or whose lookup returns no user or another user. | None for sessions made by `LoginUser`; a session an app builds itself needs `user_id` and an `expires_at` (Unix seconds, int64). |
| The app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32. | Generate new keys (`openssl rand -base64 64` and `openssl rand -base64 32`); a new `AppKey` signs every user out once. |
| `CookiePath` and `CookieDomain` now apply to every Iridium cookie (auth session, CSRF token, anonymous ID), not only the CSRF cookie. | None unless they were set for the CSRF cookie alone. After the upgrade, a session cookie written with `Path=/` survives the first logout: rotate `AppKey` or wait out `SessionMaxAge`. |
| `ErrorPages` answers an HTMX request's error in the response body (the client's error toast shows it) instead of a notification over SSE with an empty body. | None; code that watched SSE for these notifications should read the response. |
| Production HSTS is `max-age=31536000` instead of `max-age=31536000; includeSubDomains; preload`. | Set `config.StrictTransportSecurity` to the old value to keep it. |

## INPUT
- **S2-13 / SC-2: login throttling and password-check cost.** Options: (a) a limiter inside `LoginUser` counting
  failed attempts per identifier and per client address (the address from a configurable trusted-proxy setting),
  returning `ErrTooManyAttempts` (in memory, so per instance; limits in config, for example 5 failures per identifier
  per 15 minutes); (b) leave throttling to apps behind a documented hook (`LoginUser` consults an optional limiter
  interface), and fix the example limiter to count failed submissions only; (c) in any case, cap concurrent password
  comparisons (a semaphore of about half the CPUs) so a flood of login posts cannot take the whole server's CPU; (d)
  bcrypt cost 14 → 12 for new hashes (stored hashes keep their own cost; optionally rehash on the next login).
  Recommendation: (a) + (c) + (d).
- **SC-1 / RV-5: revoking a session.** A cookie copied before logout stays valid until its `expires_at` (up to
  `SessionMaxAge`, 8 hours by default), since the store keeps no server-side state. Options: (a) a per-user session
  version (the user model or a small table) stored in the session at login and compared in `user.SessionUser`, bumped
  on logout, password change or "sign out everywhere"; (b) a server-side session store; (c) accept and document.
  Recommendation: (a), since `SessionUser` is now the one place every request checks.
- **SC-8: what the scaffold mounts.** The scaffold's panel mounts Compression, Spa and ErrorPages only, with no auth
  middleware (`AuthMiddleware()` empty), no CSRF check, no panic recovery and no security headers, and generates no
  login page; nothing in the docs or README says what to add. Options: (a) the scaffold mounts `RecoveryMiddleware`,
  `SecurityHeaders` and `CSRFMiddleware` in `Middleware(...)`, and generates a login page and `RequireUserAccount` in
  `AuthMiddleware(...)` with a user type to fill in; (b) (a) without auth, plus a comment where auth goes; (c) `NewPanel`
  mounts recovery, security headers and CSRF itself (a panel always has them; `SkipDefaults()` to opt out). Recommendation:
  (c) for recovery, headers and CSRF (safe for every panel, no scaffold drift), plus (a)'s login page and auth in the
  scaffold.

## Left to do
Order from the lead: owner decisions FST-11 (Q8) and S1-4 (Q9); AUDIT.md flags S3, S5, SSE1, MW1, NT1; the P3 suspects
(SC-5, SC-9 to SC-12, SC-14, SC-16, SC-17) and RV-6.

For section 3: the rendered button of an action `Can` refuses is still shown (sec3 SC-11, second half); hiding it would
need `Can` evaluated with the button's context, a visible UX change to decide there. A panel menu action over a model
other than `any` (`MenuActionResolvable[*ctxPanel.PanelMenu, T]`) registers its callback under a context factory key
that only exists for `any` (menu_action_resolvers.go registers `*ActionResolvable[…PanelMenu…, any]`), to check there.

## Checks run
- `go build ./...`; `go vet` on the touched packages.
- `TZ=UTC go test -count=1 -p 2` on `./bootstrap/... ./core/action/... ./core/table/... ./core/page/... ./core/panel/...
  ./core/widget/... ./core/resource/... ./test/integration/... ./core/driver/... ./core/context/... ./core/auth/...
  ./network/... ./core/notification/... ./core/iridium/... ./config/ ./cmd/... ./view/...`: clean.
- `./core/form/` record-change tests (under the lock).
- Chromium e2e: `notifications.spec.ts` 21/21; `form.spec.ts`, `nav.spec.ts`, `repeater.spec.ts` 56/57, the failure is
  the known `form.spec.ts:114` (CSP, fails on main).
