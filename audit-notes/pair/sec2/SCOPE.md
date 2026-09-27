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
