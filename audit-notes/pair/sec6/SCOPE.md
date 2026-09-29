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
