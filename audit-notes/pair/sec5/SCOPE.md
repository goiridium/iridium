# Section 5: bootstrap, config, drivers, support (Go)

Implementer branch: `audit/s5-bootstrap` (off `audit/hardening` once sections 2–4 merge) · notes:
`audit-notes/s5-bootstrap.md` · new finding IDs: `S5-<n>`. Shared files: this directory.

## Files (read every hand-written line)

`files.txt` next to this file (~6,100 lines, generated from the old coverage map, so a few files may already have been
read in round 1: `core/types/value.go` by the form state auditor; skip what the round 1 notes mark Full). Areas:
`bootstrap/**` (registry, views, resolvers, batch, defaults, auth policies already in section 2), `config`,
`i18n/translator.go`, `core/collections`, `core/tools`, `core/iridium/id`, `core/driver/**` (the GORM driver and the
shared driver suite `drivertest`; the slice driver was read in phase 1), `core/enum`, `core/logger`, `core/globals`,
`core/interfaces.go` (read in phase 1), `view/theme`, `view/utils`. `core/security/csp` belongs to the CSP section.

## What to look for

- **GORM driver:** SQL built from request input (identifiers, sort/filter/search columns, operators, `LIKE` escaping),
  pagination bounds, nested relations, transactions and error mapping (`driver.ErrNotFound`), parity with the slice
  driver and whether `drivertest` actually exercises both the same way (the round 1 TBL-14 INPUT: drivers match filters
  differently, time filters match nothing in the slice driver).
- **Bootstrap/registry:** registration at boot vs at request time, the lazy `register*Once` race (R1), view registry
  fallbacks, `Must*` helpers returning nil.
- **Config:** unsafe defaults (cookie flags, asserts in production: Q3), environment parsing.
- **i18n:** locale negotiation from `Accept-Language` (malformed input), missing keys, fallback.
- **Collections/tools:** ordered map and set semantics, copy-on-write correctness under concurrency.
- Flags from AUDIT.md "Still to fix": R1, LG1, A3, A4.

## Before the implementer starts (reviewer idle time)

Read the files in full and record suspects as `SC-<n>` in `review.md` here, with evidence and a suggested test; prove
the important ones with probes.

## Owner decisions for this section

- **sec5 SC-6 (2026-09-28): secure by default (option a).** Only an explicit development value (`development`, `dev`,
  `local`, `test`) relaxes the safety defaults; anything else, including an unset `AppEnv`, gets production settings
  (`Secure` session cookies, internal asserts off, no `./test_files` storage path). Log a clear startup warning when
  running with development settings. Breaking change: list it with the migration "set `AppEnv` to `development` for
  local work". Check the scaffold (`cmd/iridium` templates), docs, examples, e2e and integration servers set it.

## Implementer order (set by the lead after section 4 merged)

Base: `audit/hardening` after the section 4 merge. SC-1 (GORM scoped delete) and SC-5 (`AppKey` length) are already
fixed by section 2 (S2-2, S2-5). The reviewer has read every file here; suspects SC-1..SC-10 in `review.md` (probes in
`audit-notes/pair/_reviewer-probes/`: `zz_reviewer_gorm_test.go`, `zz_reviewer_config_test.go`). Prove each with your
own regression test first. Order:

1. SC-2 (P2): default GORM filters and searches send the Go field name as the SQL column (`CountryCode` → "no such
   column"; the table answers 500) while sorting maps it; the slice driver works.
2. SC-7 (P2): the slice driver matches filter values as case-insensitive substrings, GORM matches exactly; make them
   agree (decide which is the documented contract from the filter types and docs; if genuinely ambiguous, INPUT) and add
   filter/search/sort parity cases to `core/driver/drivertest` so both drivers are held to them (round 1 TBL-14).
3. SC-6 = owner decision Q10 (above): secure by default for an unset or unknown `AppEnv`.
4. SC-3 (LIKE wildcards `%`/`_` unescaped in search), SC-4 (`gormdriver.Get[T]` shares and mutates one driver;
   `SetGlobalDB` ignores a second DB), SC-8 (custom translations lost at `Initialize`; app locales never used), SC-9
   (registry entry points panic before registration), SC-10 (fast/slow value-parse paths disagree).
5. AUDIT.md flags: R1 (lazy `register*Once` race), LG1 (error text concatenated into printf formats), A3 (asset option
   race), A4 (no validators for embedded assets). Fix the unambiguous ones; the rest INPUT.
