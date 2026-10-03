# Section 11: final checks (date and time fields after section 8)

Branch `audit/s11-final`, from `origin/audit/hardening` at `b8a9db71` (sections 9 and 10 merged). Pair: implementer
(this file) and the section 8 reviewer (verdicts S11-RV-n). New finding IDs `S11-<n>`.

The final check found test/e2e/tests/modal_form.spec.ts:39 failing on every run. The disabled date-only Founded picker
rendered `2026-09-22T00:00:00.000` where the owner's test expected `…T13:05:56.000`. That is FM48's calendar-date
rendering (Q20), not a fault in the picker. Asked first whether a save rewrote the stored value: a disabled field never
did, but an enabled date-only or time-only field the user left alone did (S11-1). The lead agreed that Q20 is about
which date a field shows and picks, not about rewriting a value nobody edited.

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S11-1 | P2 (data loss) | core/field/components/time_resolvable.go (`StateFromModel`, `StateForModel`, `readDateState`, `readClockState`, `keepInstant`) | Regression from FM48 (bb3e0416) and FM47 (4a157bb1). A date-only field read a stored value into the form state as its calendar date, and a time-only field as its clock on year 0, so every save of the form wrote that back. A stored 2026-09-22 13:05:56 in a date-only field became midnight UTC, and a timestamp in a time-only field lost its date, although nobody touched the field. A disabled field kept its value. Now a stored value that isn't in the field's own form (date-only: not midnight UTC; time-only: not year 0) stays in the state as its instant, with its exact offset (local mean time included). The field shows its date in the field's location, or its clock in the app's zone, and a save leaving it alone stores it unchanged. Picking the date or clock already shown is no change; another date is stored at midnight UTC and another clock on year 0, as before. docs/forms.md says so. | FIXED 902f302e |
| S11-2 | P3 (test) | core/form/time_roundtrip_test.go `editSchedule` | The helper behind the section 8 time tests (FM46, FM47, FM48) set up stateful forms with a new config, which dropped the zone `pinAppZone` had just set. Every "app zone UTC / Toronto" subtest therefore ran in the process's zone (`time.Local`), and those zones were covered only by running the package under each TZ. `editSchedule` keeps the pinned zone; the existing tests pass with it under TZ=UTC and TZ=America/Toronto. | FIXED 0561a0e7 |
| S11-3 | test | test/e2e/tests/modal_form.spec.ts, test/e2e/server | The disabled date picker spec expected the pre-FM48 rendering and failed on every run. It never checked the stored value either: the 13:05:56 was only put into the form state and the form's action saved nothing, so a rewrite could not have been seen. City 1 gets a stored Founded with a time of day through `/e2e/reset?founded=…`, the modal form saves for real, and `GET /e2e/city?id=1` reads the city back. The spec expects the calendar date in the disabled input and checks that the save changed the name and left Founded at 13:05:56. | FIXED 8bd35f38 |
| S11-4 | test | test/e2e/tests/ui.spec.ts (seven tabs) | (S10-RV-2.) The spec checked only `connected === false` for a hidden tab, which also holds while an EventSource is still open and reconnecting. It now also checks that the stream object is gone (`source === null`). | FIXED 0c324c80 |

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| S11-1 | core/form `TestUntouchedDateAndTimeOnlyFieldsKeepTheStoredValue`: date-only, disabled date-only and time-only fields; untouched, the value shown picked again, another value; slice driver and GORM SQLite; app zones UTC and Toronto; under TZ=UTC and TZ=America/Toronto | date-only untouched and the same date: `stored 2026-09-22 00:00:00 +0000 UTC after the save, want 13:05:56 kept`; time-only: `stored 0000-01-01 13:05:56 +0000 UTC after the save, want 2026-09-22 13:05:56 kept`; the disabled field and another value pass on the old code too |
| S11-2 | core/form `TestTimeOnlyMidnightSurvivesSaveAndReload`, `TestDateOnlyFieldsKeepTheirCalendarDate`, `TestDateTimeBeforeStandardTimeKeepsItsSeconds` with the pinned zone in effect | none: they pass on the field code before and after S11-1 |
| S11-3 | e2e modal_form.spec.ts "a disabled date picker is submitted exactly as the server rendered it" | before 8bd35f38 (the final check's report): the disabled input held `2026-09-22T00:00:00.000`, the spec expected `2026-09-22T13:05:56.000`, on every run |
| S11-4 | e2e ui.spec.ts "seven tabs over plain HTTP all load, and a tab shown again gets events at once" | guard (passes on the current code) |

## Review

- S11-RV-1 (8bd35f38), S11-RV-2 (0c324c80), S11-RV-3 (0561a0e7), S11-RV-4 (902f302e): waiting for verdicts.

## Behaviour changes

| Change | Migration |
|---|---|
| Untouched date-only and time-only values are stored unchanged. A stored time that isn't midnight UTC in a date-only field, or a stored value off year 0 in a time-only field, is saved back as it was unless the user or the app changes it; before, any save wrote the field's own form (the date at midnight UTC, the clock on year 0). (S11-1) | None. To normalise stored values, set them from the app (a value the app sets is written in the field's own form) or migrate the column. |
| `/e2e/reset?founded=` and `GET /e2e/city` in the e2e test server (test only). | None. |

## Checks run

- Go probes first (real saves, slice driver and GORM SQLite, both zones): the disabled date-only field kept 13:05:56; an enabled one and a time-only one were rewritten.
- With 902f302e, through pair/locked.sh, one package per hold: core/form, core/field/components, core/blocks/bfield, test/integration/..., core/table/... ok under TZ=UTC and TZ=America/Toronto.
- Chromium e2e on port 18807: modal_form, ui, date_picker and live_widgets specs, 28 passed. Earlier, with 8bd35f38 alone, modal_form and live_widgets passed (9), and with 0c324c80 ui.spec passed (17).
