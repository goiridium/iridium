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
