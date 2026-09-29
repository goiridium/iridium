# Section 6: generator, CLI, translations, examples, test servers (Go)

Implementer branch: `audit/s6-tools` (off `audit/hardening` once sections 3–5 merge) · notes: `audit-notes/s6-tools.md`
· new finding IDs: `S6-<n>`. Shared files: this directory.

## Files (read every hand-written line)

`files.txt` next to this file (~7,300 lines): `tools/generate_builders` (the builder generator; reviewing it covers
every `GENERATED METHODS` section across the framework, so also spot-check a few generated sections against it),
`cmd/iridium` and `cmd/alias` (the CLI and its templates: the scaffold must produce a safe, compiling app; see
section 2's scaffold decision), `i18n/translations` (9 locales: key parity, placeholder counts and types per key,
untranslated strings), `test/e2e/server` and `test/integration` (test servers: they must reflect how apps are meant to
be configured, e.g. `AppEnv`, `AppKey`, security middleware), `core/page/example` (example pages ship in the module:
check them for unsafe patterns users will copy, e.g. the IP rate limiter and the login pages).

## What to look for

- Generator: builders that drop state, copy-by-reference bugs in `Copy`, wrong nil handling, generics edge cases.
- CLI: path handling when writing files (overwrites, traversal via names), templates producing insecure defaults.
- Translations: missing keys, extra/missing placeholders, wrong argument types, HTML in strings rendered unescaped.
- Examples/test servers: patterns that would be unsafe if copied into an app.

## Before the implementer starts (reviewer idle time)

Read the files in full and record suspects as `SC-<n>` in `review.md` here, with evidence and a suggested test.

## Owner decisions for this section (2026-09-29)

- **Scaffold: quick update, not a redesign.** The owner will make a full scaffold rework an official job later. Here:
  `iridium init` must generate an app that compiles against the current API and runs; `make:resource` must generate
  compiling code, refuse to overwrite existing files (unless a `--force` flag), refuse names that escape the target
  directory, and not panic without arguments. Keep the templates close to what exists; don't redesign them.
- **Q12 (sec2 SC-8): no middleware is auto-mounted on panels.** The scaffold includes it instead: the generated panel
  mounts `RecoveryMiddleware`, `SecurityHeaders` and the CSRF middleware, with a clear place for auth
  (`RequireUserAccount` and a login page, following the example login page).
- **Login throttling (sec2 S2-13) stays open for the owner.** Fix the example limiter's bugs as bugs (section 6 SC-4 and
  sec2 SC-2's example notes): count failed login attempts only, expire attempts after the window even while an address
  keeps visiting, don't let fresh addresses evict an active block, and take the client address from a trusted-proxy
  setting instead of one shared bucket behind a proxy. Don't add framework-level throttling to `LoginUser`.

## Implementer order (set by the lead after section 5 merged)

The reviewer has read every file here; suspects SC-1..SC-10 in `review.md` (SC-10, the `ViewPage` helper, was fixed in
section 4). Prove each with your own regression test first (for the CLI: a test that generates into a temp directory
and runs `go build` / `go vet` on the output). Order:

1. SC-1 (P2): `iridium init` generates code that doesn't compile (`.Pages()` no longer exists) and sets up no auth.
   Quick update per the owner decisions above: compiles against today's API, mounts `RecoveryMiddleware`,
   `SecurityHeaders` and CSRF in the generated panel (Q12: nothing is auto-mounted by the framework), with a clear place
   for `RequireUserAccount` and a login page based on the example. A test must build the generated app.
2. SC-2 (P2): `make:resource` output doesn't compile; it overwrites hand-edited files silently, panics without
   arguments, and writes outside the resources directory for names like `../../x`. Fix all four; add a `--force` flag
   for overwriting. A test must build the generated resource.
3. The example rate limiter (owner decision above, and SC-4): count failed attempts only, expire the window, don't let
   fresh addresses evict an active block, trusted-proxy client address. Don't add throttling to `LoginUser`.
4. SC-5 (`Rules(...)` replaces earlier rules instead of appending), SC-6 (the hour-increment message says "Minutes" in
   all 9 locales), SC-7 (the builder generator ignores template errors and leaves a stray directory when its tests
   run), SC-8 (the e2e server listens on all interfaces with a user signed in; the integration app mounts no auth,
   CSRF or security headers), SC-3 (alias generator flags), SC-9 (leftover `short` command).
5. Review the builder generator once for the whole codebase: spot-check generated sections in a few packages against
   the templates (copy-by-reference in `Copy`, nil handling, returned types), and record that the generated builders
   are covered by this review.

Record in the notes that a full scaffold rework is the owner's planned follow-up.
