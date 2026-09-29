# Section 3 notes: rules, actions, blocks

Branch `audit/s3-rules-actions`, based on `audit/hardening` @ `b32f9d2f` (sections 1 and 2 merged). Implementer notes;
the reviewer's verdicts and suspects are in the pair's `review.md` (`audit-notes/pair/sec3/review.md` when the lead
copies it in) and answered under Review below. Suspects keep the reviewer's `SC-<n>` ID; new findings are `S3-<n>`.

## Files read
| File | Status | Note |
|---|---|---|
| static/js/utils/shortcut.js | Full | |
| core/attributes/shortcuts/shortcuts.go | Full | |
| view/blocks/button.templ | Full | |
| view/core/field/layout/menu_action.templ | Partial | MenuButton |
| view/core/table/table_row.templ | Partial | row action cells |
| static/js/components/table.js | Partial | keyboard handlers (row navigation, pagination, type-to-search) |
| static/js/components/modal.js | Partial | keydown handler |
| Section 3 file list (`pair/sec3/files.txt`) | Full (reviewer) | the reviewer read every file in the list; see its SEARCH line |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-8 | P2 | static/js/utils/shortcut.js | A button's shortcut is a window keydown listener that clicked the button on any matching key, wherever the focus was. A shortcut without Ctrl/Cmd/Alt fired while the user typed: `Shortcut("D")` clicked its action on every `d` typed into a field, `Shift+N` on each capital N, `Delete`/`Enter` on those keys, and the character was swallowed. A page button also answered while a modal covered it. Now a shortcut without Ctrl/Cmd/Alt ignores keys pressed in inputs (other than button types), textareas, selects and contenteditable elements (through open shadow roots), and while a modal (`[aria-modal="true"]`, visible) is open only buttons inside it answer. Covers every `x-shortcut` user: action buttons, menu actions, page tabs, form tabs, tab filters. | FIXED 7871d4ed |
| S3-1 | P2 | static/js/utils/shortcut.js `shortcutMatches` | Modifiers the shortcut does not name were ignored, so `Shortcut("C")` fired on Ctrl+C: copying page text clicked the button and the copy was prevented (also Ctrl+A, Ctrl+F, Ctrl+R, Cmd+C, and Ctrl+Alt+K for Ctrl+K). Ctrl, Cmd and Alt must now be exactly those named; Shift stays optional unless named (capital hints, symbols like `?`); AltGr (Ctrl+Alt) still types its characters. | FIXED 25e07010 |
| SC-8 (RV-1) | P3 | static/js/utils/shortcut.js `isBehindOpenModal` | (Reviewer's note on 7871d4ed.) With a confirmation dialog open over a modal form, a button in the covered form still answered its shortcut (any open modal containing it was enough), so a modal action with a shortcut could be clicked again behind its own confirmation. Only the topmost open modal counts now: an open `<dialog>` (showModal puts it in the top layer), else the last open `[aria-modal]` in the document. | FIXED eb2bd5b5 |
| S3-2 | P2 | static/js/utils/shortcut.js; view/core/table/table_row.templ (row actions) | A table renders each row action on every row (`for _, action := range row.Actions`), and each copy's `x-shortcut` registered the same key on window, so one key press clicked the action on every visible row: `Shortcut("E")` on an edit action sent one request per row; a delete action without confirmation would delete the whole page of rows. A button inside `tr[data-row-id]` now answers only when that row, or something in it, has focus (the table focuses a row on click and on arrow-key navigation); with no row focused a row action's shortcut does nothing. | FIXED d6330f2b |
| S3-2 (RV-6) | P3 | static/js/components/table.js `handleRowNavigationKeydown` | (Reviewer's note on d6330f2b.) On a table with search, the table's keydown listener (registered first) typed a focused row's plain-letter key into the search and moved focus there, so the row action's shortcut then found focus outside the row and did nothing. The table now leaves a key alone when an enabled `x-shortcut` button on the focused row matches it. | FIXED 6a2a0c96 |
| SC-1 | P2 | core/rules/general.go (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`), arrays.go (`ArrayMinCount`, `ArrayMaxCount`, `ArrayCountBetween`) | The length and count rules skipped any value that was only whitespace, so 50 spaces passed `MaxLength(5)` and every text input's implicit `LengthBetween(0, 100)` and were stored (or refused by a shorter column with a 500); 10 blank entries passed `ArrayMaxCount(5)`. Only an empty value (`""`) is skipped now, as the other string rules already did; `Required` still treats whitespace as missing. On the built-in select and radio, `In` already refused blank entries, so the array half matters for custom fields. | FIXED 2d0b7782 |
| S1-12 | P3 (security) | core/field/components/file_upload_concrete.go `Validate`; core/rules/types.go | (From section 1.) The upload route answers a refused upload with the rule's message, but a developer's `FileRule` can return any error, so its raw text (`invoice lookup: dial tcp 10.0.0.5:5432: connection refused`) reached the client. `rules.NewValidationError` now returns a `*rules.ValidationError`; only that type (also when wrapped) becomes an `UploadRefusedError` with its message; any other error is logged (now as a `%v` argument, not part of the format) and answered "Bad request". | FIXED 974a7b1d |
| SC-5 | P2 | core/rules/numbers.go `StepFrom` | The step check divided floats and allowed 1e-9 of a step, but the division's rounding error grows with the value: `Step(0.01)`, every number input's default, refused about 1 amount in 25 between 1,000,000.00 and 1,010,000.00 (first: 1000000.19; `1234567.89` → "Must be a multiple of 0.01"). Value, base and step are now compared exactly as the decimals their shortest representations spell (`big.Rat`, about 20 µs at worst for extreme floats); epsilon still widens the check. | FIXED d83a028d |

## Regression verification
| ID | Test | Old-code failure |
|---|---|---|
| SC-8 | test/js/shortcut.test.js `a shortcut without Ctrl, Cmd or Alt leaves keys typed into a field alone`, `while a modal is open only the buttons inside it answer shortcuts` (`shortcuts still fire outside fields, and with Ctrl, Cmd or Alt inside them` guards the allowed paths) | `D typed into a text input: the button was clicked`; `a modal is open: the page button behind it was clicked` |
| S3-1 | test/js/shortcut.test.js `a shortcut does not fire when Ctrl, Cmd or Alt is held and it names none of them`, `copying with Ctrl+C on the page leaves a button with the shortcut C alone` | `Ctrl+C (copy) on Windows matched the shortcut C`; `Ctrl+C clicked the button` |
| SC-8 (RV-1) | test/js/shortcut.test.js `a confirmation dialog over a modal form covers the form's buttons` | `the confirmation is open: the modal form's button behind it was clicked` |
| S3-2 | test/js/shortcut.test.js `a row action's shortcut acts on the focused row only` (three row buttons with `E`; none focused, row 2 focused, row 3's button focused) | `no row has focus: one key press clicked the action on rows 1,2,3` |
| S3-2 (RV-6) | test/js/table_selection.test.js `a row action shortcut on the focused row takes its key before the table search` | `the row action's key was typed into the table search` |
| SC-1 | core/rules `TestLengthAndCountRulesCountWhitespace`; core/form `TestLengthRulesRefuseLongWhitespaceValues` | `MaxLength(5): 50 spaces: accepted` (and tabs, `MinLength(3)` two spaces, `ExactLength` line breaks, `LengthBetween`, `ArrayMaxCount`/`ArrayCountBetween` ten blanks); form: `Code="…50 spaces": status 200, stored {ID:1 Code:…}; want 422` (also 150 spaces under the default limit, a textarea with 50 line breaks) |
| S1-12 | core/form `TestUploadRefusalShowsOnlyValidationMessages` | `an internal error: status 400, body "invoice lookup: dial tcp 10.0.0.5:5432: connection refused"; want 400 "Bad request"`; `a wrapped validation message: body "invoice rule: Only one invoice per order"` |
| SC-5 | core/rules `TestStepAcceptsLargeMultiplesOfASmallStep`; core/form `TestStepsCountFromTheMinimum` (new cases: a number input with the default step) | `StepFrom(0, 0.01) refused 1234567.89: Must be a multiple of 0.01` (also -1234567.89, 1234567.890, and from 0.5); form: `Amount=1234567.89: status 422 ...; want 200` |

## Review
- RV-1 (7871d4ed) OK with a P3 note (a covered modal's buttons still answered behind a confirmation): fixed in eb2bd5b5.
- RV-2 (25e07010), RV-3 (ce57ccf3) OK.
- RV-4 (d83a028d), RV-5 (eb2bd5b5) OK.
- RV-6 (d6330f2b) OK with a P3 note (type-to-search took a focused row's shortcut key): fixed in 6a2a0c96.

## Breaking changes
| Change | Migration |
|---|---|
| A keyboard shortcut without Ctrl, Cmd or Alt no longer fires while the focus is in a field, and no shortcut outside an open modal fires while it is open. | Give a shortcut that must work while typing a Ctrl/Cmd or Alt modifier. |
| A shortcut no longer fires when Ctrl, Cmd or Alt is held and it does not name that modifier (`Shortcut("C")` ignores Ctrl+C). | Name the modifier: `Shortcut("Ctrl+C")`. |
| A row action's shortcut acts only on the row that has focus (clicked or reached with the arrow keys), not on every row; on that row it takes its key before the table's type-to-search. | None. |
| Length rules (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`) and `ArrayMinCount`/`ArrayMaxCount`/`ArrayCountBetween` count a value of only whitespace; only `""` is skipped. | None, unless an optional field relied on spaces passing `MinLength`: clear the field instead. |
| `rules.NewValidationError` returns `*rules.ValidationError` (still an `error` with the same text). An upload refused by a `FileRule` shows the rule's message only when it is a `ValidationError` (wrapped or not); any other error answers "Bad request". | Return `rules.NewValidationError(message)` from a `FileRule` for a message the user should see. |

## INPUT

## Left to do
- SC-13, SC-14, SC-6, SC-7, SC-9, SC-10, SC-2, SC-3, SC-4.
- Check (from section 2's notes): a panel menu action over a model other than `any` has no context factory for its
  callback (`registerPanelMenuAction[T]` registers only the `any` key).
- `shortcuts.Shortcut.ToJavaScript` (exported, unused by the framework) emits a listener with the old matching.

## Checks run
- `npm run test:js` (375 passing) after 25e07010.
