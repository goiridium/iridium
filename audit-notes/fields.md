# Fields audit notes (round 1)

Stopped early at the coordinator's request (budget spent). Everything below FIXED has a regression test that was
run against the old code; every FLAG row is a finding from reading, with what to check or a fix sketch.

## Files read
| File | Status | Note |
|---|---|---|
| core/field/base_field_concrete.go | Full | |
| core/field/base_field_layout_concrete.go | Full | |
| core/field/base_field_layout_resolvable.go | Full | |
| core/field/base_field_resolvable.go | Full | lazy `GetDataPath`/`GetTreePath` caches not checked for races (see Left to do) |
| core/field/base_field_resolvers.go | Full | |
| core/field/base_field_rules.go | Full | |
| core/field/base_form_field_concrete.go | Full | |
| core/field/base_form_field_layout_concrete.go | Full | |
| core/field/base_form_field_layout_resolvable.go | Full | |
| core/field/base_form_field_layout_resolvers.go | Full | not in the list; read while tracing |
| core/field/base_form_field_resolvable.go | Full | |
| core/field/base_form_field_resolver.go | Full | not in the list; read while tracing |
| core/field/interfaces.go | Full | |
| core/field/relationship.go | Full | |
| core/field/resolution_result.go | Full | |
| core/field/rules.go | Full | |
| core/field/dynamic_resolvers.go (+ components, layout, repeater, tabs, wizard copies) | Full | R1 (known) |
| core/field/fieldUtil/lift.go, sanitize.go, typed.go | Full | |
| core/field/components/color_concrete.go, color_resolvable.go | Full | hand-written part |
| core/field/components/color_resolvers.go | Full | |
| core/field/components/config/date_time.go, file_upload.go, input.go | Full | |
| core/field/components/custom_concrete.go | Full | hand-written part |
| core/field/components/custom_resolvable.go, custom_resolvers.go | Full | |
| core/field/components/file_upload_concrete.go, file_upload_resolvable.go | Full | hand-written part |
| core/field/components/file_upload_resolvers.go | Full | |
| core/field/components/input_concrete.go, input_resolvable.go | Full | hand-written part |
| core/field/components/input_resolvers.go | Full | |
| core/field/components/nested/file_upload_config_{concrete,resolvable,resolvers}.go | Full | |
| core/field/components/radio_concrete.go, radio_resolvable.go | Full | hand-written part |
| core/field/components/radio_resolvers.go | Full | |
| core/field/components/range_concrete.go, range_resolvable.go | Full | hand-written part |
| core/field/components/range_resolvers.go | Full | |
| core/field/components/select_concrete.go, select_native_concrete.go, select_resolvable.go | Full | hand-written part |
| core/field/components/select_resolvers.go | Full | |
| core/field/components/switch_concrete.go, switch_resolvable.go | Full | hand-written part |
| core/field/components/switch_resolvers.go | Full | |
| core/field/components/text_area_concrete.go, text_area_resolvable.go | Full | hand-written part |
| core/field/components/text_area_resolvers.go | Full | |
| core/field/components/time_concrete.go, time_resolvable.go | Full | hand-written part |
| core/field/components/time_resolvers.go | Full | |
| core/field/layout/tabs/tab_resolvers.go | Full | |
| core/field/layout/wizard/wizard_step_resolvable.go, wizard_resolvable.go | Full | hand-written part |
| core/field/layout/wizard/wizard_concrete.go, wizard_resolvers.go | Full | |
| core/field/layout/card_concrete.go, fieldset_concrete.go | Full | |
| view/blocks/fields/time.templ, text_input.templ, select.templ, radio.templ, color.templ, range.templ | Full | |
| view/core/field/layout/wizard_step.templ | Full | |
| static/js/components/date_picker.js | Full | |
| tools/generate_builders/templates/resolvable_form_fields.go | Partial | first 140 lines (DefaultValue, Disabled, ReadOnly builders) |

Followed outside the area (not audited): `core/form/lifecycle.go` (codec canonicalisation, defaults, file upload
lifecycle), `core/form/decoder.go`, `core/form/form_state_transport.go` (file references, browser projection),
`core/context/ctxForm` (`SerializeState`, `InitializeStateValue`, `FormValues`), `core/blocks/bfield` (time, text,
select, colour blocks), `core/rules` (numbers, lengths, files, regex).

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FLD-1 | P1 | components/time_resolvable.go `StateForDisplay` | A `DefaultValue`/`DefaultValueFn` on a time field with a `Location`/`Timezone` enters the draft as a wall clock in the field's zone, but the display projection read any non-RFC 3339 draft value in the application zone (`time.Local` unless `config.TimeZone`) and converted it again: 14:30 UTC showed as 06:30 instead of 10:30 in Toronto on a UTC server; only right on a server running in the picker's zone. The saved value was already right. The display now reads a bare wall clock in the field's zone, like every other codec path. | FIXED 149e92c |
| FLD-2 | P1 | components/time_resolvable.go `StateFromBrowser`/`StateFromModel`/`StateForModel`/`ParseState` | Time-only fields (`HideCalendar`) send a year-1 wall clock. The codec turned it into an RFC 3339 instant in the field's zone, but year 1 is local mean time (Toronto -05:17:32) and RFC 3339 drops the offset's seconds, then saving converted it back: 10:45:30 saved as 10:44:58 (Toronto) / 10:45:58 (Kolkata); after reload it showed 16:01:58 on a UTC server with `Timezone("America/Toronto")`, or 10:44:26 on a Toronto server without a picker zone, drifting on every save. A time-only value now stays a bare wall clock through every step; the decoder reads it in the app zone, which is how `ParseTypeToValues` writes it back. | FIXED 7f961ec |
| FM17 | P3 | layout/wizard `WizardResolvable.Schema` | Non-step children were accepted and silently not rendered. Now panics at boot with a clear message, like `TabContainerResolvable.Schema`. | FIXED a2d34bd |
| FM18 | P3 | layout `CardConcrete`/`FieldSetConcrete` | Dead `GetGridClasses`/`GetSpanClasses` removed. | FIXED 39391fe |
| FLD-3 | P3 | components/time_resolvable.go (canonical format) | Date/datetime values before a zone adopted standard time (Toronto before 1895, Amsterdam before 1937, Monrovia before 1972) also lose the offset's seconds in RFC 3339: a date-only 1880-07-01 in Toronto saved as 1880-06-30T23:59:28 and redisplayed as June 30 (observed with a probe). Fix sketch: when `offset%60 != 0`, format the canonical state in UTC (exact instant); check that date-only DB columns east of UTC still get the right day. | FLAG |
| FLD-4 | P2 | time-only fields, `core/form/decoder.go` encoder | On a server whose app zone is UTC, a time-only midnight (`0001-01-01T00:00`) decodes to `time.Time{}`, so it reloads empty (encoder writes "" for zero). Options: store time-only values with year 0 (the encoder already keeps year <= 0 clocks unchanged), or leave it. Recommendation: year 0, since it also removes the LMT conversion in the encoder. | INPUT |
| FLD-5 | P2 | date-only mode (time_resolvable + decoder) | A date-only field showing a DB DATE loaded as UTC midnight (pgx) displays the previous day whenever the app zone or the picker zone is west of UTC (the encoder converts to the app zone, the display to the field zone). Options: treat date-only values as calendar dates (use the value's own Y-M-D, no zone conversion) or keep instant semantics and document "set Location(time.UTC) for DATE columns". Recommendation: calendar-date semantics for date-only mode. | INPUT |
| FLD-6 | P3 | core/blocks/bfield/time_concrete.go `GetCustomConfig`; time_resolvers.go | flatpickr `minDate`/`maxDate`/`enable` are formatted `2006-01-02` in the bound's own location, not the field's, while the server rules compare instants; with `DisplayFormat` set, flatpickr also parses these strings with the custom format. Client and server can disagree about the boundary day. Fix sketch: pass bounds converted to the field location (`.In(location)`) and as full date-times flatpickr can parse, or as `Date` via JSON ISO strings. | FLAG |
| FLD-7 | P1 (security) | components/select_concrete.go `GenerateImplicitRules`, select_resolvers.go | A remote-search select (`SearchResultsUsing`) has no server-side key validation: any submitted key is accepted and saved (the resolver even adds the submitted key to the options with the default label callback). In a multi-tenant app a forged key can point at another tenant's record. `HasCustomKeyValidation` is never set (`ValidateKey` only appends a rule). Fix sketch: `ValidateKey` sets `HasCustomKeyValidation`; otherwise only keys in the empty-search results, or accepted by a developer-set `OptionLabelFromValue` (error = unknown), are valid, and the resolver adds a current value to the options only when the label lookup succeeds. Breaking for apps without either (migration: add `OptionLabelFromValue` returning an error for unknown keys, or `ValidateKey`). | FLAG |
| FLD-8 | P2 | select_resolvable.go `Multiple`, `Copy`, `SearchResultsUsing` | `SearchResultsUsing` registers the search route on the resolvable's `Actionable`; `Copy()`/`cloneSelectResolvable` (used by `Multiple()`) build a fresh `Actionable`, so `SearchResultsUsing(...).Multiple()` (and repeater copies) likely lose the route while keeping `SearchesRemoteBool`. Not confirmed: check the rendered `RemoteSearchURL` and that the route is registered for that order. | FLAG |
| FLD-9 | P3 | select/native select/radio `GenerateImplicitRules`, `filterSelectValues`, views | A nil options map (`OptionsOrderedMap(nil)`, `SelectConcrete.Options(nil)`) panics on every render (`.Keys()`, `.Get`, `.Items()` on nil). Fix sketch: treat nil as an empty ordered map in the resolvers/concretes. | FLAG |
| FLD-10 | P1 | components/file_upload_resolvable.go `FileRules` | `FileRules(...)` stores rules in `RulesArr`, which nothing reads: developer file rules (types, sizes) are silently not enforced. Fix sketch: resolve them onto `FileUploadConcrete` and run them in `Validate` against the proposed files. | FLAG |
| FLD-11 | P2 | components/file_upload_concrete.go `Validate`, `GenerateImplicitRules` | `MaxFilenameLength` (default 250) is never enforced server-side; a non-`Multiple` upload accepts several files in one request and its field value has no `Single` rule. Fix sketch: add `rules.MaxFilenameLength` to both rule sets, reject `len(fs) > 1` when not multiple, add `rules.Single()` when not multiple. | FLAG |
| FLD-12 | P2 | components/color_* | No server-side validation of the colour value: any string (any length) is saved, though the picker only produces `#rrggbb`. Fix sketch: implicit `rules.Regex("^#[0-9a-fA-F]{6}$")` (empty allowed). | FLAG |
| FLD-13 | P1 | range_concrete.go, input_concrete.go `GenerateImplicitRules` | `rules.Step` counts steps from 0, the browser from `min`: `Range().Min(5).Max(100).Step(10)` (browser values 5, 15, 25...) fails server validation for every browser value; same for a number input with `MinValue` not a multiple of the step. Not yet proven with a test. Fix sketch: validate `(n - min) / step` when a minimum is set. | FLAG |
| FLD-14 | P2 | text_area_concrete.go `GenerateImplicitRules` | `MaxLength`/`MinLength` count runes of the submitted value, where browsers submit line breaks as CRLF but count them as one character for `maxlength`: a textarea at its limit with line breaks fails server validation. Fix sketch: count with `\r\n` normalised to `\n`. | FLAG |
| FLD-15 | P2 | custom_concrete.go `Component`; view/core/field/layout/wizard_step.templ | `CustomConcrete.Component()` ignores `Hidden`/`HiddenFn` (every other field returns `NopComponent`), and the wizard step view renders children without an `IsHidden` check (card, fieldset, tab and grid views check it). A hidden custom field (or repeater) inside a wizard step is rendered, which can expose content meant to be hidden. Fix sketch: `NopComponent` when hidden in `CustomConcrete`, and `if !f.IsHidden()` in the wizard step view. | FLAG |
| FLD-16 | P2 | select_resolvers.go (static options) | A submitted or stored value not in the current options is silently cleared (`ctx.SetArr(path, filtered)`) rather than rejected: a forged key saves as empty, and on an edit form whose stored value is no longer an option (archived category) saving any other change wipes it. Options: reject with a validation error in action requests and keep clearing only for live requests (dependent options), or keep. Recommendation: reject on action. | INPUT |
| FLD-17 | P3 | core/blocks/bfield/constants (text input) | Every text `Input` defaults to a maximum length of 100 (enforced in the browser and on the server), which rejects ordinary long values (URLs, titles). Options: no default maximum, a larger default, or keep and document. | INPUT |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| FLD-1 | core/form `TestTimeFieldTimezone/datetime_defaults_render_in_the_resolved_picker_location`, `.../callback_defaults_use_the_resolved_picker_location` | `got "2026-07-01T06:30:00.000"` and `got "2026-01-14T20:30:00.000"` under both TZ=UTC and TZ=America/Toronto (server zone pinned in the test) |
| FLD-2 | core/field/components `TestTimeOnlyValuesKeepTheirClockThroughSaveAndReload` | `expected the saved clock 10:45:30, got 10:44:58` (both Toronto cases), `got 10:45:58` (Kolkata) |
| FM17 | core/field/layout `TestWizardSchemaRejectsChildrenThatAreNotSteps` | `expected a wizard with a field outside any step to panic` |
| FM18 | (removal of dead code) | n/a — build and vet |

## Breaking changes
| Change | Migration (one line) |
|---|---|
| `WizardResolvable.Schema` panics on a child that is not a `WizardStepResolvable` | Wrap the fields in a `WizardStep(...)`; they were never rendered before. |
| Removed `CardConcrete.GetGridClasses/GetSpanClasses`, `FieldSetConcrete.GetGridClasses/GetSpanClasses` | Use `fieldUtil.BuildGridColsClass` / `fieldUtil.BuildColumnSpanAttrs`. |

## INPUT (owner decisions)
### FLD-4 — how should a time-only value be stored?
Options: year 0 (`0000-01-01T…`, encoder keeps the clock, no zero-time clash, no LMT conversion) · keep year 1 (midnight
on a UTC app zone reloads empty). Recommendation: year 0.
### FLD-5 — zone semantics of date-only fields
Options: calendar date (no zone conversion; DB DATE values show their own day) · instant (current; set
`Location(time.UTC)` for DATE columns). Recommendation: calendar date.
### FLD-16 — select values that are not among the current options
Options: reject on action requests (clear only on live requests) · keep clearing silently. Recommendation: reject on action.
### FLD-17 — default maximum length of text inputs (100)
Options: none · larger · keep and document. Recommendation: no default maximum (developers opt in).

## Out of area
- core/form/decoder.go encoder — year-1 times (the picker's own time-only year) are converted to the app zone; the year <= 0 guard does not cover them, so a UTC-based time-only model value (e.g. from a DB TIME column) shows shifted on a non-UTC server — related to FLD-4.
- core/form/lifecycle.go `RunLoadLifecycle` field `MutateStateBeforeFill` loop — receives canonical draft state (RFC 3339 for time fields) while live hooks receive the display wall clock; string-typed hooks on time fields see two formats — pass the display projection.
- core/blocks/bfield/time_concrete.go `GetCustomConfig` — see FLD-6.

## Checks run
- `TZ={UTC,Europe/Berlin,America/Toronto,Asia/Kolkata,Pacific/Auckland} go test -count=1 ./core/form -run TestTimeFieldTimezone` at 149e92c: ok (UTC and Berlin failed on the base).
- `TZ={UTC,America/Toronto,Asia/Kolkata} go test -count=1 -p 2 ./core/form/ ./core/field/...` at 149e92c: ok.
- `go test -count=1 -p 1 ./core/field/...` with FLD-2, FM17, FM18: ok.
- `go build ./... && go vet ./...`: clean at the tip.
- **Not run after 7f961ec:** `./core/form` (its test binary compile did not finish under the shared machine's memory pressure). Run `TZ=UTC go test -count=1 ./core/form` and `TZ=America/Toronto go test -count=1 ./core/form` first; the existing time-only subtests of `TestTimeFieldTimezone` were checked by reading only.

## Left to do
- Confirm FLD-2 against the full `core/form` suite under TZ=UTC and TZ=America/Toronto (see Checks run).
- Fix the FLAG rows, most important first: FLD-7 (remote-search key validation), FLD-10 (FileRules ignored), FLD-13 (step base), FLD-15 (hidden custom field in wizard steps), FLD-11, FLD-12, FLD-14, FLD-8 (confirm first), FLD-9, FLD-6, FLD-3.
- Not read: views for switch, text area, native select, file upload and custom field wrapper (`view/blocks/fields/*.templ` other than those listed); generated builder sections (only the DefaultValue/Disabled/ReadOnly part of the template).
- Not checked: data race on the lazy `GetDataPath`/`GetTreePath` caches in `base_field_resolvable.go` when a resolvable is first addressed during concurrent requests (e.g. a `SchemaFn` tree); `ctxForm.SerializeState` defaults for nil pointers of other typed fields.
