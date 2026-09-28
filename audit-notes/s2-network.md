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
| network/middleware/compression.go, spa.go, cors.go | Full | |
| network/http.go | Full | static asset handler |
| core/iridium/iridium.go | Partial | `Serve`: timeouts, shutdown |
| core/notification/action.go, action_temporary.go, action_request.go, action_resolver.go, persisted.go, slicestore/store.go | Full | |
| core/files/local_file_upload.go | Partial | `Load` |
| core/form/record_overlay.go | Full | row origins, `restoreRow`, row keys |
| core/form/lifecycle.go | Partial | `currentFormModel`, `reconcileSavedModel`, `resolveForm`, `collectionRowFields` |
| core/form/form_state_transport.go | Partial | submission policy, state contract, `setRepeaterStateMetadata` |
| core/form/form_resolvers.go | Partial | context factories, fill resolver, action resolver after a save |
| core/field/base_field_concrete.go, base_field_resolvers.go | Partial | read-only fields |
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
| S2-14 | P3 | network/middleware/panic_catch.go, compression.go, spa.go, error_pages.go | (AUDIT MW1, with the RV-16 follow-ups.) A panic after Compression had started its gzip body got `RecoveryMiddleware`'s plain-text 500 appended to it (a 200 whose gzip stream ended in text). Recovery now aborts the connection once part of the response is out. Compression no longer flushes a panicking handler's buffer on the way out, and the writers that hold output back (Spa's page capture, ErrorPages' held error, Compression's first 512 bytes) can drop it unsent, so Recovery mounted inside them (`AppendPanelMiddleware`) still answers a clean 500 while nothing has been sent. The 500 no longer carries the headers the handler set for its unfinished response (HX-Trigger, HX-Redirect, HX-Location, Content-Disposition), which htmx acted on as if the request had succeeded (RV-31, pre-existing). | FIXED 423de542, 4286f9c4, 01b006fa, bb4b700d |
| S2-15 | P3 | network/middleware/spa.go | (SC-9.) Spa passed any panel path with a dot through as a static file: a record page such as `/admin/users/a.b@example.com` got no page shell on reload and no `no-store`. Static assets are served outside the panel, so a dotted path is now a page like any other. | FIXED d4e9939c |
| S2-16 | P3 | network/http.go | (SC-10.) Precompressed `.br`/`.gz` static assets were sent without `Vary: Accept-Encoding` (a shared cache could serve brotli to a client that cannot read it), and `/static/assets/` listed its directories. | FIXED 796f04d0 |
| S2-17 | P2 | core/iridium/iridium.go `Serve`, network/sse/sse.go | (AUDIT S3.) An open SSE stream never finishes, so shutdown waited out the whole 30 s drain whenever a tab was open, then logged "graceful shutdown failed" (Docker's 10 s stop timeout kills first). `Broker.Close` ends every stream and refuses new ones; `Serve` calls it through `RegisterOnShutdown`. | FIXED c589befc |
| S2-18 | P3 | core/notification/slicestore/store.go | (AUDIT NT1.) `List`/`Get` handed out the stored record pointers that `MarkRead` writes under the lock: a data race with the inbox render. They now return shallow copies. | FIXED 18377eb2 (test split 5f6612bc) |
| S2-19 | P3 | core/context/context.go `Reload` | (SC-5.) Without `HX-Current-URL` (a plain form post, an HTMX request without the header), `Reload` sent the client to the path with the panel prefix stripped: `/settings` instead of `/admin/settings`, a 404. | FIXED bae6bacb |
| S2-20 | P3 | core/context/ctxTable/table.go, core/context/context.go | (SC-17.) `RefreshTable` replaced `HX-Trigger`, dropping a notification or navigation refresh added before it, and `AppendHXTrigger` dropped a header holding bare event names. | FIXED e3ab3724 |
| S2-21 | P3 | core/notification/action.go `Invocation` | (SC-16a.) An action payload over 8 KiB (its size depends on user data) panicked the request after the change it reported was saved. The action is now left off the notification, with an error log. | FIXED 19df42ab |
| S2-22 | P3 | core/notification/persisted.go `PersistAll` | (SC-16b.) `PersistAll` broadcast `persisted-notifications-changed` to every client of every panel, so all of them refetched their unread count. It now pings each recipient. | FIXED 370fac6c |
| S2-23 | P3 | core/notification/notification.go | (SC-14.) A notification sent to a user was rendered in the app's default language, not the recipient's (`user.LocaleProvider`). Fixed. The other two points: the recipient's context has no panel path, which the client's relative-action fix-up already covers (ACCEPTED); an anonymous visitor with no anonymous cookie yet gets a new ID that no stream listens on, only before its first SSE connection sets one (ACCEPTED). | FIXED 82017c17 |
| S2-24 | P3 (security) | core/notification/action_temporary.go, action.go | (SC-11a, SC-11b.) Temporary action tokens were a bare HMAC under `AppKey`, which also signs the session cookies; they are now signed with a key derived for this purpose. A token can be used again until it expires (24 hours by default); `ValidFor` now says so, and an action that must not run twice checks the state it changes (ACCEPTED as documented; single use would need server-side state). | FIXED 20713cd9 |
| S2-25 | P3 (security) | core/files/local_file_upload.go `Load` | (SC-11c.) `Load` served every stored upload `inline`. The upload field's own route cannot be opened by navigation (sealed state and a header), but an app that serves uploads through `Load` on its own route rendered an uploaded HTML or SVG file in its origin. Only raster images, PDFs and plain text are inline now, everything else is an attachment, with `nosniff`. (The commit body says the load URL could be opened; that is only true of app routes.) | FIXED 7041265a |
| S2-26 | P3 (security) | network/middleware/cors.go | (SC-11d.) Listing `"null"` (or an empty entry) in `AllowedOrigins` admitted sandboxed frames and `file:` pages with credentials and the CSRF token header. Both are refused even when listed. | FIXED bcfac545 |
| S2-27 | P1 | core/form/form_resolvers.go | (FST-11 = FORM-11, owner decision Q8.) A create form on a route without a record parameter that stays after saving came back bound to the new record while still posting to the create route; its next live update or save answered 400. It now comes back as a fresh create draft after the save's success notification. | FIXED 5ddf86c4 |
| S2-28 | P3 (security; only a repeater that shows its row key) | core/form/record_overlay.go, lifecycle.go, form_state_transport.go | (S1-4, owner decision Q9.) A repeater that shows its rows' key took a stored row's key from the draft, so a submission could give that row another row's key and the save wrote it over the other row. On rows loaded from the record, the fields the key comes from (an `ID`/`Id` field, or whatever `GetID` reads) are read-only, a browser change to them is refused like any read-only field's, and the save keeps the stored key regardless. Rows added in the draft keep an editable key. | FIXED eed4ca70 |
| S2-29 | P3 | core/iridium/iridium.go `Serve` | (AUDIT S5.) `ReadTimeout` (30 s) covers the whole request body, so a large upload over a slow link is cut off, and it could not be changed. `config.ReadTimeout` now sets it (30 s when unset). A longer deadline on the upload route alone (`http.ResponseController.SetReadDeadline`) would also need every writer in front of the route to unwrap, which Compression's does not, so the setting is server-wide. | FIXED 5a3657a3 |
| SC-16c | P3 | core/notification/action_resolver.go | The toast action token travels in the query string, so it reaches access logs. It is bound to the recipient's user or anonymous session and checked against the request's cookie, so a logged token is useless alone; moving it to the body would also need the modal form routes of an action to carry it. | ACCEPTED |
| SC-12 | P3 | core/context/ctxkeys/ctxkeys.go | Request-context keys are exported untyped strings (`"ir-user"`, …), so another package using the same string collides (staticcheck SA1029). A typed key changes the constants' type: every app that passes one where a string is expected stops compiling, and some of them (`AuthSessionID`, `AnonSessionID`, `FormBindingID`) are cookie and session names, not context keys. Sketch for a major version: `type Key string` for the context keys only, with accessors. | FLAG |
| SSE1 | P3 | network/sse/sse.go | (AUDIT SSE1.) The broker's buffers (10 queued messages, 20 per client) drop events under a burst, with a warning; an edge-triggered event (sent only on a change) then leaves the page stale until the next change. Sketch: coalesce per client by event type (the latest `persisted-notifications-changed` or table refresh replaces a queued one) and send current state on reconnect. A behaviour change in delivery, so left for a decision. | FLAG |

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
| S2-14 | network/middleware `TestRecoveryAbortsAResponseThatHasStarted`, `TestRecoveryAnswersAPanicBehindAnUnsentCompressionBuffer`, `TestRecoveryInsideThePanelMiddlewareAnswersWith500`, `TestRecoveryDropsTheHeadersOfTheUnfinishedResponse` (`TestRecoveryAnswersAPanicBeforeTheResponse`, `TestCompressionSeesSpaThroughRecovery` and the "already compressed" case guard the rest) | `the error message was appended to the started gzip body (Content-Encoding "gzip")`; `the connection was aborted (net/http: abort Handler); nothing had been sent`; full page, full page over the compression buffer, HTMX fragment: `connection aborted: true, want false (status 200)`; `Recovery outside, htmx=false: the 500 carries HX-Trigger: "{\"notify\":{\"message\":\"Saved\"}}"` (and HX-Redirect, Content-Disposition, in every order) |
| S2-15 | network/middleware `TestSpaTreatsADottedRecordPathAsAPage` | `/admin/users/a.b@example.com: went through page wrapping false, Cache-Control ""` (and `/admin/releases/v1.2`) |
| S2-16 | network `TestStaticAssetsVaryOnEncodingAndListNoDirectories` | `Accept-Encoding "br": status 200, Vary []`; `/static/assets/js/: status 200 ... <pre><a hre…` |
| S2-17 | core/iridium `TestServeShutsDownPromptlyWithAnOpenSSEStream` | `Serve was still draining 5 s after SIGTERM with an SSE stream open` |
| S2-18 | core/notification/slicestore `TestListedRecordsDoNotChangeUnderTheReader`, `TestListingWhileMarkingReadIsRaceFree` (`-race`) | `a record handed to a reader changed when the store marked it read`; under `-race`: `WARNING: DATA RACE` |
| S2-19 | core/context `TestReloadKeepsThePanelPrefix` | `non-HTMX Reload redirected to "/settings?tab=mail", want /admin/settings?tab=mail`; HTMX: `HX-Location` path `/settings` |
| S2-20 | core/context `TestAppendHXTriggerKeepsBareEvents`; core/context/ctxTable `TestRefreshTableKeepsTheOtherTriggers` | `HX-Trigger lost "refresh-table": map[notify:map[message:Saved]]`; `HX-Trigger is not JSON: "refresh-table"` |
| S2-4 (RV-6) | core/context `TestUserRefusesUserIDZero` | `User() = (&{0 unsaved@example.com }, true) for a session with user_id 0` |
| S2-21 | core/notification `TestNotificationActionPublicAPIRejectsInvalidDefinitionsAndPayloads` (updated) | `panic: notification action payload exceeds 8 KiB` |
| S2-22 | core/notification `TestPersistAllPingsOnlyItsRecipients` | `a user who received nothing was pinged: data: {"type":"persisted-notifications-changed","payload":null}` |
| S2-23 | core/notification `TestNotificationSentToAUserUsesTheirLanguage` | `the toast is not in the recipient's language (want "Ignorer la notification")` (the button read "Dismiss notification") |
| S2-24 | core/notification `TestTemporaryActionTokensAreSignedWithTheirOwnKey` | `a token signed with the bare AppKey was accepted` |
| S2-25 | core/files `TestLoadServesOnlySafeTypesInline` | `page.html: Content-Disposition "inline; filename=page.html", want attachment with its file name` (also logo.svg, notes.xhtml); `no X-Content-Type-Options: nosniff` for every file |
| S2-26 | network/middleware `TestCORSNeverAllowsTheNullOrigin` | `Origin "null" was allowed (Access-Control-Allow-Origin "null")` (and `""`) |
| S2-27 | core/form `TestCreateFormThatStaysOnThePageStartsAFreshDraftAfterSaving` (RerenderAfterSubmit, DisableReloadAfterSubmit: save, live update, second save, success notification) | `the form after saving still holds the saved values; want a fresh create draft`; `live update on the form shown after saving: status 400, body "This form can no longer be continued. Reload it to continue."` |
| S2-29 | core/iridium `TestServerReadTimeoutComesFromTheConfig` | new option: does not compile on the old code (`undefined: newServer`, `cfg.ReadTimeout undefined`); the 30 s was hard-coded in `Serve` |
| S2-28 | core/form `TestRestoredRowKeepsItsStoredKey` (internal: `ID` and `GetID` keys), `TestRepeaterKeepsTheKeysOfItsStoredRows` (read-only on stored rows, editable on an added row, forged submission) | `ID-keyed row saved as {ID:12 Note:changed}, want ID 11`; `GetID-keyed row saved as {Code:B-2 …}, want code A-1`; `Items[0].ID of a stored row is editable`; `rows after the submission: [{ID:12 Note:forged … Secret:s1} {ID:12 Note:b … Secret:s2}]; want row 11 kept and row 12 untouched` |

## Review
- RV-1 (9089ffc5) OK, note: every modal request (live updates, select searches) now builds the action's context, one
  extra `FindByID` per request for a row action. Accepted: the check has to see the record.
- RV-2 (8bf94191) OK, note: a composite-key model without an `id` column has no `PrioritizedPrimaryField`, so its
  `Delete` now errors ("has no primary key"). `core.Model` is single-ID and `FindByID`/`Update` never supported
  composite keys either; ACCEPTED, noted here.
- RV-3, RV-4, RV-8 OK.
- RV-5 (e0e977db) OK, note: a session cookie copied before logout stays valid until `expires_at` (stateless cookie
  store). Owner decision Q11: keep and document (26f61d31).
- RV-6 (31eb9db2) OK, note: `user_id` 0 is still accepted; to refuse it in `SessionUser` (P3, with the P3 batch).
- RV-7 (9d6a15de) OK, note: a short `AppKey` now stops an existing deployment from starting. Listed under Breaking changes.
- RV-9 (6e8e36f7) OK, note: with a non-"/" `CookiePath`, the session cookie an app wrote with `Path=/` before upgrading
  survives the first logout after it. Migration line added under Breaking changes.
- RV-10 (02e737a0) OK, note: the capture writer has `Unwrap` but no `Hijacker`, as before (`http.ResponseController`
  reaches the underlying writer through `Unwrap`). ACCEPTED.
- RV-11 (da1d02f3) OK, note: only the framework's record-change broadcast is panel-scoped; an app's own
  `Broadcast`/`UpdateByFEID` stays app-wide unless it goes through `ForPanel`. The `Broadcast` doc comment now says so (49045aaf).
- RV-12 to RV-15, RV-18, RV-19, RV-21, RV-24 to RV-26, RV-28, RV-29 OK.
- RV-16 (423de542) OK with two P3 follow-ups, both done: (a) Compression no longer flushes a panicking handler's
  buffer (4286f9c4); (b) Recovery inside Spa, ErrorPages or Compression answers 500 while their output is unsent
  (01b006fa). See S2-14.
- RV-17 (d4e9939c) OK, note: an app's own dotted non-HTML panel route (`/admin/reports/export.csv`) is now wrapped
  like every other non-HTML panel route (buffered, `no-store` unless it sets its own). Listed under Breaking changes.
- RV-20 (18377eb2) OK, test note: the concurrent half could not run on the old store after the first half failed;
  split into `TestListingWhileMarkingReadIsRaceFree` (5f6612bc), which reports the race on the old store.
- RV-22 (e3ab3724) OK, note: the ctxTable test name in commits.md fixed (`TestRefreshTableKeepsTheOtherTriggers`).
- RV-23 (0e009fe1) closes RV-6.
- RV-27 (20713cd9) OK, breaking note: listed under Breaking changes.
- RV-30, RV-32, RV-33 OK (RV-33: the early return for a fresh create draft skips only re-sealing the old draft's
  token; no server-side cleanup is lost).
- RV-31 (01b006fa) OK, P3 note (pre-existing, every order): headers the handler set before panicking (HX-Trigger's
  success toast, HX-Redirect/HX-Location, Content-Disposition) went out with the 500. Fixed in bb4b700d.
- The reviewer's probe without registered views: the ErrorPages full-page case still aborts, because rendering the
  error page panics inside Recovery's defer. Only a bare test setup has no views; ACCEPTED.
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
| `RecoveryMiddleware` aborts the connection when a panic comes after part of the response was sent, instead of appending its message to it. Its 500 no longer carries the HX-* and Content-Disposition headers the handler had set. | None. |
| A panel path with a dot in it is a page: on a full navigation it is wrapped in the panel shell (HTML) and gets `Cache-Control: no-store` and `Vary: HX-Request`. An app's own dotted non-HTML panel route (`/admin/reports/export.csv`) is now buffered whole like other non-HTML panel routes. | Set `Cache-Control` on such a response if it should be cached, or serve large downloads outside the panel. |
| `/static/assets/` no longer lists directories. | None. |
| An action payload over 8 KiB leaves the action off the notification (logged as an error) instead of panicking. | Put an ID in the payload and load the rest in the action. |
| `PersistAll` pings only its recipients' streams, not every client. | None. |
| Temporary notification action tokens are signed with a derived key: buttons sent before the upgrade (valid 24 hours by default) answer `ErrNotificationActionInvalid` afterwards. | None; send the notification again if it matters. |
| `LocalFileUploader.Load` serves only raster images, PDFs and plain text inline; other files download (`Content-Disposition: attachment`), all with `X-Content-Type-Options: nosniff`. | Serve a file that must open in the browser from your own handler with your own headers. |
| CORS never allows the `"null"` origin or an empty one, even when listed. | Serve the local tool from a real origin and list that. |
| A create form on a route without a record parameter that stays after saving shows a fresh create form, not the saved values (owner decision Q8). | To show the new record, redirect to its page from the form's action. |
| On repeater rows loaded from the record, a shown key field (`ID`/`Id`, or what `GetID` reads) is read-only; a submission changing it is refused (owner decision Q9). | To give a stored row a new key, remove it and add a new row. |

## Owner decisions
- **Q8 (2026-09-28), FST-11 = FORM-11, option (a):** a create form that re-renders after saving re-renders a fresh
  create draft with the success notification. Done as S2-27; the HTTP test saves, updates the re-rendered form live
  and saves it again (two records, never a 400).
- **Q9 (2026-09-28), S1-4, option (a):** pin stored repeater row keys: on rows from the record a shown key field is
  read-only and the stored key wins over a submitted one; new rows stay editable. Done as S2-28; the test forges a
  submission giving a stored row another row's key and checks neither row is overwritten.
- **Q11 (2026-09-28), SC-1 / RV-5 session revocation, option (c):** keep the stateless cookie sessions and document
  them. A session cookie copied before logout keeps working until its `expires_at`. Options considered: (a) a
  per-user session version stored in the session at login and compared in `user.SessionUser`, bumped on logout,
  password change or "sign out everywhere" (needs the user model or a table); (b) a server-side session store. Reason:
  Iridium runs with no files or services, and the owner wants to keep that; a server-side revocation list may be
  revisited later. Documented in 26f61d31: `docs/sessions.md` and the doc comments on `LoginUser`, `LogoutUser`,
  `SessionMaxAge` and `AppKey` (logout clears the cookie in that browser only; mitigations: a shorter
  `SessionMaxAge`, 8 hours by default, and rotating `AppKey` to sign every user out). No code change.

## INPUT
- **S2-13 / SC-2: login throttling and password-check cost.** Options: (a) a limiter inside `LoginUser` counting
  failed attempts per identifier and per client address (the address from a configurable trusted-proxy setting),
  returning `ErrTooManyAttempts` (in memory, so per instance; limits in config, for example 5 failures per identifier
  per 15 minutes); (b) leave throttling to apps behind a documented hook (`LoginUser` consults an optional limiter
  interface), and fix the example limiter to count failed submissions only; (c) in any case, cap concurrent password
  comparisons (a semaphore of about half the CPUs) so a flood of login posts cannot take the whole server's CPU; (d)
  bcrypt cost 14 → 12 for new hashes (stored hashes keep their own cost; optionally rehash on the next login).
  Recommendation: (a) + (c) + (d).
- **SC-1 / RV-5: revoking a session.** Decided: owner decision Q11 above (keep stateless sessions, documented).
- **SC-8: what the scaffold mounts.** The scaffold's panel mounts Compression, Spa and ErrorPages only, with no auth
  middleware (`AuthMiddleware()` empty), no CSRF check, no panic recovery and no security headers, and generates no
  login page; nothing in the docs or README says what to add. Options: (a) the scaffold mounts `RecoveryMiddleware`,
  `SecurityHeaders` and `CSRFMiddleware` in `Middleware(...)`, and generates a login page and `RequireUserAccount` in
  `AuthMiddleware(...)` with a user type to fill in; (b) (a) without auth, plus a comment where auth goes; (c) `NewPanel`
  mounts recovery, security headers and CSRF itself (a panel always has them; `SkipDefaults()` to opt out). Recommendation:
  (c) for recovery, headers and CSRF (safe for every panel, no scaffold drift), plus (a)'s login page and auth in the
  scaffold.

## Left to do
Nothing in this section's scope: every item is FIXED, INPUT, FLAG or ACCEPTED above. Open for the owner: INPUT S2-13
(login throttling) and what the scaffold mounts; FLAG SC-12 (typed context keys) and SSE1
(dropped events).

For section 3: the rendered button of an action `Can` refuses is still shown (sec3 SC-11, second half); hiding it would
need `Can` evaluated with the button's context, a visible UX change to decide there. A panel menu action over a model
other than `any` (`MenuActionResolvable[*ctxPanel.PanelMenu, T]`) registers its callback under a context factory key
that only exists for `any` (menu_action_resolvers.go registers `*ActionResolvable[…PanelMenu…, any]`), to check there.

## Checks run
- At 49045aaf, under the core/form lock: `go build ./...`, `go vet ./...`, `TZ=UTC go test -count=1 ./...` clean;
  `TZ=America/Toronto go test -count=1 ./core/form/... ./core/field/... ./core/notification/... ./core/context/...`
  clean.
- After bb4b700d (network/middleware only): `go vet ./network/middleware/`, `TZ=UTC go test -count=1 ./network/...`
  clean.
- `go test -race` on ./core/notification/slicestore/ (both store tests).
- Chromium e2e: `notifications.spec.ts` 21/21; `form.spec.ts`, `nav.spec.ts`, `repeater.spec.ts` 56/57, the failure is
  the known `form.spec.ts:114` (CSP, fails on main).
