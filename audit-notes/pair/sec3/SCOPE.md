# Section 3: rules, actions, blocks (Go)

CSP stays deferred (owner, 2026-09-27). Implementer branch: `audit/s3-rules-actions` (off `audit/hardening` once
sections 1 and 2 merge) · notes: `audit-notes/s3-rules-actions.md` · new finding IDs: `S3-<n>`. Shared files: this
directory (`commits.md`, `review.md`).

## Files (read every hand-written line)

The list with line counts is in `files.txt` next to this file (~5,300 lines): `core/rules/**` (strings, numbers,
dates, arrays, booleans, files, general, dynamic, custom, helpers, types, utils), `core/action/**` (actions, menu
actions, action resolvers/routing, traits), `core/blocks/**` (buttons, tab buttons, config) and `core/blocks/bfield`
(the block-level field wrappers), `core/attributes/**` (live, bulk actions, select, action, shortcuts). Files already
read in full earlier (`action_resolvers.go`, `action_routing.go`, `rules/helpers.go`, `attributes/action.go`) are
context; re-read them only where a finding touches them.

## What to look for

- **Rules:** wrong accept/reject on edge inputs (empty vs missing, whitespace, Unicode and grapheme length, NaN/Inf and
  hex floats (FM4 note), overflow, time zones and DST in date rules, arrays with duplicates or nil entries,
  catastrophic regexes, regexes compiled per request), rules that silently pass when misconfigured, messages with
  wrong placeholders, and whether every rule is enforced on the server for every field type it's attached to.
- **Actions:** authorization (`Can`/`CanFn` checked on every route an action registers, including modal forms,
  confirmations, bulk and menu actions; hidden or disabled actions still callable), record lookup and scope (an action
  on record A reached with record B's ID), confirmation bypass, redirects built from input (open redirect), halt and
  error paths (500s, asserts at request time), shared state between requests (the F1/FM6 class).
- **Blocks and attributes:** escaping of labels, icons, URLs (`javascript:`), tooltips; shared attribute maps mutated
  during a render.

## Before the implementer starts (reviewer idle time)

Read the files in full and record suspects as `SC-<n>` in `review.md` here (same header format as section 1), with
evidence and a suggested test; prove the important ones with probe tests, as in section 2.

## Owner decisions for this section

- **sec3 SC-11 (2026-09-28): hidden and disabled actions refuse their routes.** Owner: "when it's hidden, that
  HiddenFn function essentially acts like a middleware on that route ... block hidden action routes", consistent with
  PGS-9 for widgets. Filament does the same: an action's `isDisabled()` is true when it is disabled, hidden or
  unauthorized, and `mountAction`/`callMountedAction` refuse it. So `Hidden`/`HiddenFn` and `Disabled`/`DisabledFn`
  (and `Can`, see SC-12) are evaluated per request on every route an action registers (callback, modal form fill,
  live and action routes, confirmations, bulk and menu actions), answering like a failed `Can`.

## Implementer order (set by the lead after section 2 merged)

Base: `audit/hardening` @ `b32f9d2f` (sections 1 and 2 merged). SC-12 and SC-11 (owner decision Q5) are already fixed
by section 2 (S2-1, `9089ffc5`): check the fix still covers every action route type you touch, but don't redo it.
The reviewer has read every file here; its suspects are SC-1 to SC-14 in `review.md` (probes in
`audit-notes/pair/_reviewer-probes/`: `zz_reviewer_rules_test.go`, `zz_shortcut_probe.test.mjs`). Prove each with
your own regression test first. Order:

1. SC-8 (P2): single-key action shortcuts fire while the user types in an input/textarea and swallow the keystroke
   (`static/js/utils/shortcut.js`; JS tests in `test/js`).
2. SC-5 (P2): `Step` uses an absolute tolerance, so `Step(0.01)` (the number input default) refuses `1234567.89`.
3. SC-1 (P2): length and array-count rules skip whitespace-only values, so `MaxLength(5)` accepts 50 spaces.
4. From section 1: S1-12 (P3, security-ish): a custom `FileRule`'s raw error text reaches the client in the upload
   refusal; surface only `rules.ValidationError` messages (fix sketch in `audit-notes/s1-followups.md`).
5. SC-13 (bulk actions: unbounded IDs, one lookup each, comma splitting), SC-14 (message argument types: `Digits`
   prints `%!s(int=3)`, date bounds print `+0000 UTC`), SC-6, SC-7, SC-9, SC-10, then SC-2, SC-3, SC-4 (SC-2/3/4 may be
   INPUT: they change what values the rules accept).
