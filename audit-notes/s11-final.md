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
| S11-1 | P2 (data loss) | core/field/components/time_resolvable.go (`StateFromModel`, `StateForModel`, `readDateState`, `readClockState`, `keepInstant`) | Regression from FM48 (bb3e0416) and FM47 (4a157bb1). A date-only field read a stored value into the form state as its calendar date, and a time-only field as its clock on year 0, so every save of the form wrote that back. A stored 2026-09-22 13:05:56 in a date-only field became midnight UTC, and a timestamp in a time-only field lost its date, although nobody touched the field. A disabled field kept its value. Now a stored value that isn't in the field's own form (date-only: not midnight UTC; time-only: not year 0) stays in the state as its instant, with its exact offset (local mean time included). The field shows its date in the field's location, or its clock in the app's zone, and a save leaving it alone stores it unchanged. Picking the date or clock already shown is no change; another date is stored at midnight UTC and another clock on year 0, as before. docs/forms.md says so. Follow-up (S11-RV-4, P3): a client posting a value in the layout used to keep a local-mean-time instant ("…-05:17:32") had it stored as invalid by the browser codec while validation read it, and the save answered 500 instead of 200 or 422. The browser codec reads that layout as well, so the codec and validation agree. | FIXED 902f302e, 5a4e104f |
| S11-2 | P3 (test) | core/form/time_roundtrip_test.go `editSchedule` | The helper behind the section 8 time tests (FM46, FM47, FM48) set up stateful forms with a new config, which dropped the zone `pinAppZone` had just set. Every "app zone UTC / Toronto" subtest therefore ran in the process's zone (`time.Local`), and those zones were covered only by running the package under each TZ. `editSchedule` keeps the pinned zone; the existing tests pass with it under TZ=UTC and TZ=America/Toronto. | FIXED 0561a0e7 |
| S11-3 | test | test/e2e/tests/modal_form.spec.ts, test/e2e/server | The disabled date picker spec expected the pre-FM48 rendering and failed on every run. It never checked the stored value either: the 13:05:56 was only put into the form state and the form's action saved nothing, so a rewrite could not have been seen. City 1 gets a stored Founded with a time of day through `/e2e/reset?founded=…`, the modal form saves for real, and `GET /e2e/city?id=1` reads the city back. The spec expects the calendar date in the disabled input and checks that the save changed the name and left Founded at 13:05:56. | FIXED 8bd35f38 |
| S11-5 | P3 (SC-26, predates the audit) | core/form/form_resolvers.go (the refresh resolver) | The refresh route renders the form from its draft when the page asks for it: when its event stream comes back (a hidden tab shown again) or when the user reloads a form whose record changed. It resolved the fields without their display values, as every other route renders them, so codec fields showed their raw state: a date and time as "2026-09-22T09:05:56-04:00", and (with S11-1) a date-only field's kept instant with its time of day. In Chromium the date-only picker then sent "2026-09-22T13:05:56.000" back as a changed date, and the next save stored midnight UTC, losing the stored time; the date-and-time picker happened to send the same instant back. The refresh now renders the display values first. | FIXED 2ec46f44 |
| S11-4 | test | test/e2e/tests/ui.spec.ts (seven tabs) | (S10-RV-2.) The spec checked only `connected === false` for a hidden tab, which also holds while an EventSource is still open and reconnecting. It now also checks that the stream object is gone (`source === null`). | FIXED 0c324c80 |

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| S11-1 | core/form `TestUntouchedDateAndTimeOnlyFieldsKeepTheStoredValue`: date-only, disabled date-only and time-only fields; untouched, the value shown picked again, another value; slice driver and GORM SQLite; app zones UTC and Toronto; under TZ=UTC and TZ=America/Toronto | date-only untouched and the same date: `stored 2026-09-22 00:00:00 +0000 UTC after the save, want 13:05:56 kept`; time-only: `stored 0000-01-01 13:05:56 +0000 UTC after the save, want 2026-09-22 13:05:56 kept`; the disabled field and another value pass on the old code too |
| S11-2 | core/form `TestTimeOnlyMidnightSurvivesSaveAndReload`, `TestDateOnlyFieldsKeepTheirCalendarDate`, `TestDateTimeBeforeStandardTimeKeepsItsSeconds` with the pinned zone in effect | none: they pass on the field code before and after S11-1 |
| S11-3 | e2e modal_form.spec.ts "a disabled date picker is submitted exactly as the server rendered it" | before 8bd35f38 (the final check's report): the disabled input held `2026-09-22T00:00:00.000`, the spec expected `2026-09-22T13:05:56.000`, on every run |
| S11-1 (S11-RV-4) | core/form `TestCraftedTimeValuesAreAcceptedOrRefusedNeverAnError`: 14 crafted values (the kept layout with and without a fraction, other offsets, impossible dates and clocks, bare dates and clocks, text, empty) posted to a date-only, a time-only and a date-and-time field, app zones UTC and Toronto; each save is accepted in the field's own form or refused with 422 | at 902f302e: `status 500 "Something went wrong", want 200 or 422` for the kept layout on the date-only and time-only fields (8 cases) |
| S11-5 | core/form `TestRefreshedFormRendersAndSavesDatesAsTheFirstRender` (refresh resolver; both drivers; app zones UTC and Toronto); e2e form_refresh_dates.spec.ts "a refreshed form shows and saves its dates as before" (new page /test/city/{id}/dates; `/e2e/reset?inspected=`) | Go: `the refresh renders Opens "2026-09-22T09:05:56-04:00", Day "2026-09-22T09:05:56-04:00"; the first render showed "2026-09-22T09:05:56.000", "2026-09-22T00:00:00.000"` (Toronto; UTC alike with "…Z"); Chromium: after the refresh the date-only picker submits `2026-09-22T13:05:56.000` instead of `2026-09-22T00:00:00.000`, and a save then stores Founded `2026-09-22T00:00:00Z` |
| S11-4 | e2e ui.spec.ts "seven tabs over plain HTTP all load, and a tab shown again gets events at once" | guard (passes on the current code) |

## Review

- S11-RV-1 (8bd35f38): OK. The parent's spec fails as reported; the new one stores a real time, saves for real and reads it back.
- S11-RV-2 (0c324c80): OK. A hide path that closes the stream but keeps `source` fails the new check, which `connected === false` alone passed.
- S11-RV-3 (0561a0e7): OK. At the parent the pinned zone was dropped (a date and time showed 13:05:56 for app zones Toronto and Tokyo); at 0561a0e7 09:05:56 and 22:05:56.
- S11-RV-4 (902f302e): P3. The fix holds (16 cases fail at the parent under both TZs; no instant smuggling, min/max checked on a kept instant, repeater rows, live and refresh routes keep the value). Problem: the 500 on a posted kept-layout value; fixed in 5a4e104f.
- SC-26 (reviewer suspect, predates the audit): the refresh resolver rendered canonical state; checked in Chromium (a stored time lost on the next save), fixed in 2ec46f44 (S11-5).
- S11-RV-5 (a9e23ff5, notes): OK.
- S11-RV-6 (5a4e104f), S11-RV-7 (2ec46f44), S11-RV-8 (b3b58b78, notes): OK. The old code fails both new tests, the e2e refresh spec fails with the old resolver, and on the refresh route the other field types render exactly as on the fill route. S11-RV-4's 500 and SC-26 are closed.

## Behaviour changes

| Change | Migration |
|---|---|
| Untouched date-only and time-only values are stored unchanged. A stored time that isn't midnight UTC in a date-only field, or a stored value off year 0 in a time-only field, is saved back as it was unless the user or the app changes it; before, any save wrote the field's own form (the date at midnight UTC, the clock on year 0). (S11-1) | None. To normalise stored values, set them from the app (a value the app sets is written in the field's own form) or migrate the column. |
| A posted date or clock written with an offset that has seconds ("…-05:17:32") is read like any other date or clock instead of being refused (S11-1 follow-up). | None. |
| The refresh route renders fields as the other routes do (display values), so a time field's picker after a refresh holds what it held before (S11-5). | None. |
| `/e2e/reset?founded=&inspected=`, `GET /e2e/city`, the City `Inspected` column and the `/test/city/{id}/dates` page in the e2e test app (test only). | None. |

## Checks run

- Go probes first (real saves, slice driver and GORM SQLite, both zones): the disabled date-only field kept 13:05:56; an enabled one and a time-only one were rewritten.
- With 902f302e, through pair/locked.sh, one package per hold: core/form, core/field/components, core/blocks/bfield, test/integration/..., core/table/... ok under TZ=UTC and TZ=America/Toronto.
- Chromium e2e on port 18807: modal_form, ui, date_picker and live_widgets specs, 28 passed.
- 5a4e104f: core/form, core/field/components, core/blocks/bfield, test/integration/... ok under TZ=UTC and TZ=America/Toronto.
- 2ec46f44: core/form ok under TZ=UTC and TZ=America/Toronto, test/integration/... ok; the e2e server builds and vets. Chromium: form_refresh_dates, modal_form, date_picker, live_widgets, ui, row_components and upload specs, 52 passed; form_refresh_dates fails with the refresh resolver reverted. Earlier, with 8bd35f38 alone, modal_form and live_widgets passed (9), and with 0c324c80 ui.spec passed (17).
