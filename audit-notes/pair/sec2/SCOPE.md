# Section 2: network, sessions, auth, notifications (Go)

Owner direction (2026-09-27): **CSP is deferred.** Don't work on CSP, nonces or the Alpine/HTMX CSP builds; the
inventory is kept in `audit-notes/pair/s2-csp-inventory.md` for later. Other security headers and everything else
security-related in these files are in scope.

Implementer branch: `audit/s2-network` (off `audit/hardening` after section 1 merges) · notes:
`audit-notes/s2-network.md` · new finding IDs: `S2-<n>`. Shared files: this directory (`commits.md`, `review.md`).

## Files (read every hand-written line)

The list with line counts is in `files.txt` next to this file (~5,000 lines): `network/**` (middleware: CSRF, CORS,
error pages, headers, lang, max form size, trailing slash, SPA; routes; wrapper muxes; `http.go`), `core/context/**`
except `ctxForm` (context, cookies, session, panel/table/driver/widget/action/notification/rules contexts, keys),
`bootstrap/auth/**` (policies, validate, response, session), `core/auth/user`, `core/notification/**` (notifications,
persisted notifications, action registry/resolver/request/temporary actions, GORM store), `core/files/**` (local file
storage, metadata, read), `core/net`.

## What to look for

- **Security first:** CSRF (token generation, comparison, which methods/routes are exempt, HTMX requests), CORS
  (wildcards with credentials, reflected origins), session and cookie handling (flags, fixation, rotation on login,
  expiry, secret handling), auth middleware and policies/gates (fail-open paths, missing checks on any route),
  persisted-notification actions (who may trigger an action for whom, temporary action expiry and replay), file
  storage (path traversal, names from the request, MIME/extension checks, orphan cleanup), error pages leaking
  internals, open redirects, max form size bypass.
- **Concurrency:** the SSE broker and notification delivery, registries written at runtime, shared maps.
- **Error handling and edge cases:** request-time asserts, swallowed errors, wrong status codes, panics on odd input.
- **Flags from AUDIT.md "Still to fix":** S3 (shutdown waits the full drain while an SSE stream is open), S5
  (`ReadTimeout` cuts off large uploads), SSE1 (dropped events on bursts), MW1 (compression + panic after 512 bytes),
  NT1 (notification store shares record pointers). Fix those whose sketch is unambiguous; the rest INPUT.
- Out of section: `core/form/file_net.go` (read in round 1) is context for the file storage code.

## Before the implementer starts (reviewer, during section 1 idle time)

Read the files above in full and record suspects as `SC-<n>` in `review.md` here, with evidence and a suggested
test, so the implementer starts section 2 with a proven-out list.

## Implementer order (set by the lead once section 1 merged)

The reviewer has read every file here in full; its suspects are `SC-1`..`SC-17` in `review.md` (five proven by probes
in `audit-notes/pair/_reviewer-probes/zz_reviewer_sec2_test.go`: copy into `network/middleware` to run). Prove each
with your own regression test first, then fix. Order:

1. **sec3 SC-12 (P1 security, pulled forward from section 3):** an action's `Can` guards only its callback route;
   the routes a `ModalForm` registers skip it, so a refused user can open and submit the form and its Action runs
   (probe `zz_reviewer_modal_can_test.go`). Fix it together with the **owner decision on hidden/disabled actions**
   (section 3 SCOPE, "Owner decisions"): `Can`, `Hidden`/`HiddenFn` and `Disabled`/`DisabledFn` evaluated per request
   on every route an action registers. Read `core/action/actions` as needed (the reviewer's sec3 notes help).
1b. **sec5 SC-1 (P1 data loss, pulled forward):** `GormDriver.Delete` with no items or a zero-ID model on a
   `WithGlobalQuery`-scoped driver deletes every row in the scope (err=nil). Fix at the driver (refuse empty/keyless
   deletes and check Update), where bulk contexts allow zero IDs, and add the case to `drivertest`.
2. Proven security bugs: SC-1 (expired or copied sessions keep receiving SSE events), SC-4 (a deleted account passes
   `RequireUserAccount`), SC-7 (`RemoveTrailingSlash` open redirect), SC-3 (CSRF cookie deleted with the wrong path).
3. SC-6 (`ErrorPages` hides `http.Flusher`: SSE never connects in the scaffold's order; drops headers; toast to all
   tabs), SC-13 (one global SSE broker leaks record-change broadcasts across panels), SC-8 (scaffold mounts no
   security headers/CSRF/recovery; HSTS always `preload`), SC-2 (no login throttling; bcrypt cost 14).
3b. **Owner decisions from section 1 (2026-09-28):** FST-11 (a) a re-rendered create form becomes a fresh create
   draft; S1-4 (a) stored repeater row keys are pinned (read-only on stored rows). Details in s1-followups.md INPUT.
4. The AUDIT.md flags S3, S5, SSE1, MW1, NT1, then the P3 suspects.

Anything that is a product decision (e.g. throttling defaults, what the scaffold mounts): INPUT with options.
