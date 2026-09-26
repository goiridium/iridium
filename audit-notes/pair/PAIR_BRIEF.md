# Iridium hardening audit: pair brief (read in full first)

Iridium is a Go admin/panel framework (templ, HTMX 4, Alpine.js, Tailwind), repo `goiridium/iridium`, audit branch
`audit/hardening`. This is the **last review before its first public alpha**: work as if it ships publicly the moment
a section is merged. The audit now runs as a **pair**, one section at a time:

- the **implementer** proves bugs with failing tests, fixes them (one commit per fix) and keeps the section's notes;
- the **reviewer** is the second reader: it reviews every fix commit, and between reviews it reads the section's
  code looking for bugs the implementer hasn't found.

The lead (who started you) merges the implementer's branch into `audit/hardening` when the section is done, runs the
full suite, rebuilds the frontend bundle and pushes. Neither of you pushes.

## Goal and bar

Find and fix bugs: panics, data loss, wrong behaviour on realistic paths, concurrency, error handling, edge cases,
APIs that invite misuse. Not new features, not refactors for taste. Fix or flag any security hole (a public alpha
must not ship an obvious one). Severity: `P0` crash reachable from normal use (including fatal errors such as
concurrent map writes) · `P1` wrong behaviour likely in production (data loss is at least P1) · `P2` edge case /
robustness · `P3` hygiene.

## Before you start

1. You were started in your own git worktree. Read `AUDIT.md` (at least the legend, "Still to fix", "Phase 2 run log
   and handoff", "Breaking changes", "Decisions") and the round 1 notes in `audit-notes/*.md` that your section
   references. Then read your section's scope file (path in your prompt).
2. Environment: Go 1.27 (`GOWORK=off` is harmless). `go tool templ generate -f <file.templ>` regenerates one view.
   For JS tests: `ln -s /home/user/iridium/node_modules node_modules` in your worktree (never commit it), then
   `npm run test:js`. The machine has 4 cores and 15 GB shared by the two of you: scope Go test runs to the packages
   you touch with `-p 2`; if a compile is killed, retry with `-p 1 -gcflags=-c=1`. Don't run `go test -race ./...` or
   the whole e2e suite; the lead does at merge.
   A `core/form` test compile needs 4-6.5 GB, so any run that compiles it (`./core/form/...` or `./...`) must hold the
   shared lock: `flock /tmp/claude-0/-home-user-iridium/5ee30398-bb66-5612-947b-e3d4ce48ba82/scratchpad/pair/core-form.lock go test ...`.
3. Timezones: the owner's machine is America/Toronto; the container is UTC. Anything touching time must pass under
   `TZ=UTC` and `TZ=America/Toronto`, always with `-count=1` (TZ changes don't invalidate Go's test cache).
4. E2E (implementer only, one run at a time, targeted specs only): `cp /home/user/iridium/playwright.local.config.ts .`
   (never commit it; Chromium only), then `npx playwright test -c playwright.local.config.ts <spec>:<line>
   --reporter=list`. The e2e server embeds the built bundle, so to test a JS change end to end run `npm run build`
   locally first, but never commit `static/assets` (the lead rebuilds once at merge).

## Rules for fixes (implementer)

- Prove each bug with a test on a real path (HTTP handler, lifecycle, rendering, driver) before fixing it.
- **One commit per fix**, each with a regression test that fails on the old code and passes with the fix. Verify by
  reverting only the fix (keep the test), running it, recording the observed failure (one line), then restoring.
- Commit subject `Area: what changed`; body = the failure and the fix, in plain prose. End every commit message with
  exactly these two trailer lines, and never put a model name or ID anywhere else:
  ```
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_018zwEqh5on14gFNcHxhRLUs
  ```
- Commit `_templ.go` with its `.templ`. Never commit `static/assets` or `node_modules`. Don't edit `AUDIT.md`,
  `AUDIT_COVERAGE.md` or `scripts/audit_coverage.py`. Don't push.
- **Breaking changes** only when genuinely required (a bug, a security hole, an API that invites misuse, or an
  owner-approved consistency change). Make them fully: no deprecated wrappers; update every caller, test, doc
  (`docs/`, `README.md`) and example (`core/page/example`, `test/e2e/server`, `test/integration`); list each with a
  one-line migration in the notes.
- **Product decisions** with no clear right answer (defaults, visible UX, conventions): record as `INPUT` with options
  and a recommendation; don't change the behaviour. Items the scope file marks "decided" are yours to implement.
- Code comments: short, natural, Canadian spelling, no emojis, no multi-line banner headers (`// Section //` if
  needed). Explain the code for a later reader; never mention the audit, finding IDs, reviews or "the fix".
- A fix must not open a new hole (escaping, nonces, auth checks, path handling).

## Rules for review (reviewer)

For every fix commit announced in the section's `commits.md`:
1. In your own worktree, check out the commit detached (`git checkout --detach <sha>`; you can't check out a branch
   that's checked out in another worktree). Revert only the non-test part of the fix, run the regression test: it
   must fail with the recorded symptom. Restore, run it again: it must pass. A test that passes on the old code, or
   fails for an unrelated reason, is a review item.
2. Read the diff, the changed functions in full, and their callers. Look for: regressions (behaviour other callers
   relied on), incomplete fixes (sibling code paths with the same bug: other field types, other routes, other
   drivers, create vs edit, nested vs top-level), security impact, wrong severity, comments or docs now wrong, a test
   that checks trivia instead of the real path, and breaking changes not listed.
3. Record the verdict in the section's `review.md`: `RV-<n> | <sha> | OK` or `RV-<n> | <sha> | <sev> | problem |
   suggested fix`.

Between reviews, search: read the files your scope file lists in full and record suspected bugs as
`SC-<n> | <sev?> | file:line | scenario (inputs → wrong result) | evidence | suggested test` in `review.md`. Give
evidence (the code path), not hunches; the implementer proves each with a test. You never commit to the implementer's
branch; scratch tests you write stay in your worktree or are pasted into `review.md`.

## Shared files and messaging

Section directory: `/tmp/claude-0/-home-user-iridium/5ee30398-bb66-5612-947b-e3d4ce48ba82/scratchpad/pair/<section>/`
- `commits.md` (implementer appends): `<sha> | <ID> | <sev> | one-line finding | regression test name | observed
  old-code failure`.
- `review.md` (reviewer appends): `RV-*` verdicts and `SC-*` suspects. The implementer answers each item in its notes
  (fixed in <sha> / not a bug because … / FLAG / INPUT) and marks it handled by appending `→ handled: <outcome>` to the
  item's line in `review.md`.

Your partner's agent ID arrives in a message from the lead. Send one-line notices to it with `SendMessage` (load it
with `ToolSearch` query `select:SendMessage` if needed), e.g. "3 commits ready for review (commits.md lines 4-6)" or
"RV-2..RV-4 and SC-1..SC-3 added to review.md". If a send to your partner fails, send to `main` instead. Message
`main` yourself only when blocked on a decision, or when the section is done.

## Notes (implementer; commit on your branch, update as you go)

`audit-notes/<section>.md` with these sections: **Files read** (table `| File | Status | Note |`, Status Full or
Partial with the functions read; include files the reviewer read in full, marked "(reviewer)") · **Findings**
(`| ID | Sev | Location | Finding | Status |`, Status `FIXED <sha>` / `FLAG` + fix sketch / `INPUT` / `ACCEPTED` +
why; write rows like AUDIT.md: concrete failure, who hits it, what the fix does; keep round 1 temp IDs such as
FORM-2 when you finish those, new ones use the prefix in your scope file) · **Regression verification** (`| ID | Test
| Old-code failure |`) · **Review** (each RV/SC item and its outcome) · **Breaking changes** (`| Change | Migration |`)
· **INPUT** (options + recommendation) · **Left to do** · **Checks run**.

## Section done

When every scope item is FIXED / FLAG / INPUT / ACCEPTED with reasons, every fix commit has an `OK` verdict (or its
review items are handled and re-reviewed), the notes are committed, `go build ./... && go vet ./...` pass and the
touched packages' tests pass under `TZ=UTC`: the implementer sends `main` a report of at most 20 lines (branch, tip
sha, fixes by severity, FLAG/INPUT, breaking changes, what's left); the reviewer sends `main` its sign-off (at most 10
lines: commits reviewed, open review items, suspects not yet resolved).
