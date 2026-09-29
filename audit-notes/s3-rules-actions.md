# Section 3 notes: rules, actions, blocks

Branch `audit/s3-rules-actions`, based on `audit/hardening` @ `b32f9d2f` (sections 1 and 2 merged). Implementer notes;
the reviewer's verdicts and suspects are in the pair's `review.md` (`audit-notes/pair/sec3/review.md` when the lead
copies it in) and answered under Review below. Suspects keep the reviewer's `SC-<n>` ID; new findings are `S3-<n>`.

## Files read
| File | Status | Note |
|---|---|---|
| Section 3 file list (`pair/sec3/files.txt`) | Full (reviewer) | the reviewer read every file in the list; see its SEARCH line in `review.md` |
| static/js/utils/shortcut.js | Full | |
| core/attributes/shortcuts/shortcuts.go, core/attributes/bulk_actions.go | Full | |
| core/rules/numbers.go, helpers.go, utils.go, general.go, arrays.go, strings.go, booleans.go, dates.go, types.go, custom.go, dynamic.go, files.go | Full | |
| core/blocks/button_concrete.go, button_resolvable.go, button_resolvers.go, config/button.go | Full | |
| core/blocks/bfield/constants/text.go, range.go | Full | |
| core/action/actions/action_resolvers.go | Partial | bulk and panel menu context factories, `registerConcreteResolver`, `uniqueSelectionIDs` |
| core/action/actions/action_resolvable.go | Partial | constructors, `Callback`, `Can`, button setters |
| core/action/actions/menu_action_resolvable.go, menu_action_resolvers.go, action_concrete.go | Partial / Full | constructor, `Copy`, `Callback` / all |
| view/blocks/button.templ | Full | |
| view/core/field/layout/menu_action.templ, view/core/table/table_row.templ, view/core/modal/modal.templ | Partial | shortcut hints and row action cells; the modal shell |
| static/js/components/table.js | Partial | keyboard handlers (row navigation, pagination, type-to-search), selection payload |
| static/js/components/modal.js | Partial | keydown handler |
| core/field/base_field_concrete.go, core/field/rules.go, base_field_rules.go | Partial / Full | `Validate` / all |
| core/field/components/input_resolvable.go, input_concrete.go, range_concrete.go, file_upload_concrete.go | Partial | `Pattern`/`PatternFn`, `Copy`; implicit rules; `Validate` |
| core/form/lifecycle.go | Partial | `currentFormModel`, `resolveForm`, `resolveNodes`, `createFieldLevelContext`, `ResolveTarget` |
| core/form/record_overlay.go, file_net.go, form_resolvers.go | Partial | `restoreRecordRows`/`restoreRow`; upload refusals; the save's validation scope |
| core/context/ctxForm/field.go, core/context/ctxRules/rules.go, core/net/errors.go, config/config.go | Partial / Full | state codec helpers; all; all; limits |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-8 | P2 | static/js/utils/shortcut.js | A button's shortcut is a window keydown listener that clicked the button on any matching key, wherever the focus was. A shortcut without Ctrl/Cmd/Alt fired while the user typed: `Shortcut("D")` clicked its action on every `d` typed into a field, `Shift+N` on each capital N, `Delete`/`Enter` on those keys, and the character was swallowed. A page button also answered while a modal covered it. Now a shortcut without Ctrl/Cmd/Alt ignores keys pressed in inputs (other than button types), textareas, selects and contenteditable elements (through open shadow roots), and while a modal is open only buttons inside the topmost one answer. Covers every `x-shortcut` user: action buttons, menu actions, page tabs, form tabs, tab filters. | FIXED 7871d4ed |
| SC-8 (RV-1) | P3 | static/js/utils/shortcut.js `isBehindOpenModal` | With a confirmation dialog open over a modal form, a button in the covered form still answered its shortcut, so a modal action could be clicked again behind its own confirmation. Only the topmost open modal counts: an open `<dialog>` (top layer), else the last open `[aria-modal]`. | FIXED eb2bd5b5 |
| S3-1 | P2 | static/js/utils/shortcut.js `shortcutMatches` | Modifiers a shortcut does not name were ignored, so `Shortcut("C")` fired on Ctrl+C: copying page text clicked the button and the copy was prevented (also Ctrl+A, Ctrl+F, Ctrl+R, Cmd+C, and Ctrl+Alt+K for Ctrl+K). Ctrl, Cmd and Alt must now be exactly those named; Shift stays optional unless named (capital hints, symbols like `?`); AltGr (Ctrl+Alt) still types its characters. | FIXED 25e07010 |
| S3-2 | P2 | static/js/utils/shortcut.js; view/core/table/table_row.templ | A table renders each row action on every row, and each copy's `x-shortcut` registered the same key on window, so one key press clicked the action on every visible row (an edit sent one request per row; a delete without confirmation would delete the page of rows). A button inside `tr[data-row-id]` now answers only when that row, or something in it, has focus (the table focuses a row on click and on arrow-key navigation); with no row focused a row action's shortcut does nothing. | FIXED d6330f2b |
| S3-2 (RV-6, RV-9) | P3 | static/js/components/table.js `handleRowNavigationKeydown` | On a table with search, the table's listener (registered first) typed a focused row's plain-letter key into the search and moved focus, so the row action never ran; a plain-letter shortcut elsewhere on the page (a header action's N) both ran and went into the search, reloading the table filtered by it. The table now leaves a key alone when any shortcut on the page would take it, decided by the directive's own check (`shortcutTakesKey`: matches, active, not typed into a field, not behind a modal, on the focused row for a row action), so an inert button's key still reaches the search. | FIXED 6a2a0c96, 30367636, aee14e95 |
| S3-8 | P2 | static/js/utils/general.js, static/js/iridium.core.js | (Found by the new e2e spec.) `general.js` registered `x-shortcut` on the Alpine it imported from `alpinejs`, but the CSP entry starts `@alpinejs/csp`'s Alpine, a different instance: with `CSPMode` on, no keyboard shortcut fired at all (and the standard Alpine build was bundled into the CSP entry for nothing). With aee14e95 the table also held such a key back, so it went nowhere. `init()` registers the directive on the Alpine each entry passes it. | FIXED 4ecd4bac |
| S3-5 | P3 | view/blocks/button.templ `ShortcutAttrs`, `ShortcutHint` | `ShortcutFn` returning `""` (the way to give a shortcut to some users only) rendered an empty hint badge and an `x-shortcut` binding; `"Ctrl+"` rendered a `Ctrl+` badge for a shortcut that can never fire. A shortcut without a key renders neither, for every shortcut user. | FIXED f9c8e8f3 |
| SC-5 | P2 | core/rules/numbers.go `StepFrom` | The step check divided floats and allowed 1e-9 of a step, but the division's rounding error grows with the value: `Step(0.01)`, every number input's default, refused about 1 amount in 25 between 1,000,000.00 and 1,010,000.00 (first 1000000.19; `1234567.89` → "Must be a multiple of 0.01"). Value, base and step are compared exactly as the decimals their shortest representations spell (`big.Rat`, about 20 µs at worst for extreme floats); epsilon still widens the check. | FIXED d83a028d |
| SC-1 | P2 | core/rules/general.go (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`), arrays.go | The length and count rules skipped any value that was only whitespace, so 50 spaces passed `MaxLength(5)` and every text input's implicit `LengthBetween(0, 100)` and were stored (or refused by a shorter column with a 500); 10 blank entries passed `ArrayMaxCount(5)`. Only an empty value (`""`) is skipped now, as the other string rules already did. Minimum counts (`ArrayMinCount`, `ArrayCountBetween`'s minimum) count only entries with something besides whitespace, as `Required` treats such a value as missing; maximums count every non-empty entry (RV-7). | FIXED 2d0b7782, 95a4c6b7 |
| S1-12 | P3 (security) | core/field/components/file_upload_concrete.go `Validate`; core/rules/types.go | (From section 1.) The upload route answers a refused upload with the rule's message, but a developer's `FileRule` can return any error, so its raw text (`invoice lookup: dial tcp 10.0.0.5:5432: connection refused`) reached the client. `rules.NewValidationError` now returns `*rules.ValidationError`; only that type (also when wrapped) becomes an `UploadRefusedError`; any other error is logged (as a `%v` argument, not part of the format) and answered "Bad request". | FIXED 974a7b1d |
| SC-13 | P2 (DoS by a signed-in user) | core/action/actions/action_resolvers.go (bulk context factory) | A bulk action looked every posted ID up through the driver (one query each, no bound) before `Can`/`Hidden`/`Disabled` could refuse the request, since they need the rows: a few megabytes of IDs ran hundreds of thousands of lookups, also for a user the action refuses. More distinct rows than `config.BulkActionMaxSelection` (default 1000; one page is at most 500) is now answered 400 with a translated message (`errors.bulk_selection_too_large`, all 9 locales) before any lookup. `net.ErrorTranslationKey` honours an error's `TranslationKey()`; other errors keep their message. | FIXED 9a96163f |
| SC-13b | P3 | action_resolvers.go `uniqueSelectionIDs`; static/js/components/table.js `getSelectedRowsJSON` | Every `ids` value is split on commas (htmx 4 sends `hx-vals` arrays as one comma-joined value), so a string key containing a comma can't be selected: it becomes two unknown IDs, skipped with the "rows skipped" warning. Sketch: send `ids` as one JSON array string and parse it when it starts with `[`, keeping the comma split for other posts. | FLAG |
| SC-13c | P3 | same | The selection is still looked up one `FindByID` per row (up to the limit). Sketch: a driver `FindByIDs` (one `WHERE id IN`), for the slice and GORM drivers, used here; a driver API addition for section 5. | FLAG |
| SC-14 | P3 | core/rules/numbers.go `Digits`; dates.go (`TimeAfter`, `TimeAfterOrEqual`, `TimeBefore`, `TimeBeforeOrEqual`, `TimeEquals`) | `Digits` passed an int to a `%s` message: "Must be exactly %!s(int=3) digits". The date rules printed their bound with Go's default format in the zone it was made in: "Must be after 2026-03-01 14:30:00 +0000 UTC" for a Toronto user. `Digits` passes text; the date rules write the bound as the field's wall-clock time through its state codec (new `ctxForm.Field.FormatDateTimeState`, `ctxRules.IDateTimeStateFormatter`), without the zone, date-only at midnight, clock-only for a year-0 bound. | FIXED dacb815b |
| SC-14b | P3 | core/rules/strings.go `Same`, general.go `Prohibits`; files.go size rules | `Same`/`Prohibits` name the other field by its form path, not its label; `file_size_max`/`directory_size_max` show raw bytes. A label needs the other field's resolved label in the rule context; readable sizes need a verb change in all locales. | FLAG |
| S3-3 | P2 | core/form/lifecycle.go `resolveNodes` | Every field's rules ran on a save, hidden ones included (validation is `IncludeAll`), and fields under a hidden or disabled layout were validated before the layout locked them. A hidden field cannot be changed and the save keeps the record's value, yet a `Required` field hidden on edit with no stored value, or a hidden value breaking a rule tightened since, refused every save with 422 and nothing on screen. The failure of a hidden field, or of one under a hidden or disabled layout, no longer fails the form, except where the save takes the value from the draft: a repeater and its rows are rebuilt whole from it, so their rules still count (RV-15: the first version skipped hidden row fields too, and a value refused while shown could be saved once the field was hidden). | FIXED e577d856, ac2fa263 |
| S3-6 | P2 (pre-existing) | core/field/base_field_concrete.go `Validate`; core/form/lifecycle.go `currentFormModel` | A disabled or read-only field skips its rules (so users see no error they cannot fix), but a repeater row is saved whole from the draft, and the draft keeps a value refused while the field was editable. A row field made disabled or read-only after a refused edit (a `DisabledFn` reading another field) saves that value unvalidated. Top-level fields are safe: the save keeps the record's value for them. Sketch (reviewer's option (b) for RV-15): when restoring a stored row, overlay only the row fields that are shown and editable in that row (a per-row owned set in `restoreRecordRows`), so hidden, disabled and read-only row fields keep the stored row's value; for rows added in the draft, give such fields their default. Then hidden row fields could skip their rules as top-level ones do. It would also answer RV-30's note: since ac2fa263 a hidden row field whose draft value was refused answers 422 with its message on a field the user cannot see until it is shown again (the safe direction). Touches the row restoring of S2-28, so left for a decision. | FLAG |
| SC-6 | P3 | core/rules/booleans.go `Accepted`, `Declined` | Both mark their field required, but a rule's requiredness only sets the marker and both skipped an empty or missing value, so `Accepted` on a text/select/radio field ("type YES to confirm") saved nothing. Both now fail unless there is a value and every value is one of their answers. A hidden field's failure does not hold a save back (S3-3), so a consent shown on create only does not block edits. | FIXED eb5286bc |
| SC-7 | P3 | core/rules/types.go `CustomRule.Validate` | An unchecked type assertion: a `Custom` rule for another model (reachable through `Bail`, which takes any rule) or run outside a form panicked on every validation; a rule with no callback showed the user an untranslated internal message. Both now `logger.Assert` (a clear panic where internal asserts are on) and otherwise fail the field with `validation.general`. The builders store custom rules as `[]*rules.CustomRule[T]`, so a mismatch cannot be attached directly. | FIXED 0c2d9787 |
| SC-10 | P3 | core/blocks/button_concrete.go `Copy` | `ButtonConcrete.Copy` dropped `IsHTMLLinkBool` (latent: nothing copies a concrete button today). Fixed, with a test that sets and compares every field of the struct. | FIXED f7a84f81 |
| SC-2 | P3 | core/rules/strings.go `Email` | `Email` accepted what `net/mail` parses, including a display name, angle brackets or a comment around the address, so `Bob <bob@example.com>` was stored. The parsed address must be the whole value. A dotless domain (`bob@localhost`) is still accepted, as browsers' email inputs accept it (the suspect said they refuse it; they don't). | FIXED de815d3a |
| SC-3 | P3 | core/rules/helpers.go `parseFiniteFloat`; numbers.go `Decimals`, `Digits` | Three number spellings: Go hex floats (`0x1p4`) passed every number rule (also AUDIT's FM1 note); `Decimals` counted characters after the point, exponent included, so `1e-10` passed `Decimals(2)` while `1.5e1` was refused; `Digits` took any Unicode digit (`１２３`, `١٢٣`). Hex floats are refused like NaN/Inf; `Decimals` counts places minus the exponent; `Digits` takes 0-9 only, as `Integer` already did. Exponent forms, which number inputs send, stay valid. | FIXED 4ea359c3, c896840b, 3f915f5a |
| SC-4 | P3 | core/field/components/input_resolvable.go `Pattern`, `PatternFn`; core/rules/strings.go `Regex`, `RegexFn` | `Pattern` mirrors the HTML pattern attribute on the server, but the browser matches it against the whole value and the server matched anywhere: `Pattern("[0-9]+")` accepted `abc1def` from a crafted post. A second `Pattern`/`PatternFn` call left the first server rule in place. The mirrored rule is anchored as the browser anchors it (`^(?:p)$`) and a later call replaces it. An invalid pattern failed every value silently; it is now logged (once). `Regex` itself stays unanchored, as its doc comment says. | FIXED badc95d1, fbbf4a7e |
| S3-4 | P3 | core/action/actions/action_resolvers.go `registerPanelMenuAction` | (Section 2 carry-over.) A panel menu action over a model other than `any` (`NewMenuActionResolvable[*ctxPanel.PanelMenu, Account]`) had no context factory or button resolver: rendering it panicked and its route answered 500. Both are registered for the action's model as well as `any`. | FIXED c999ca91 |
| SC-11, SC-12 | P1 (security) | core/action/actions | Fixed by section 2 (S2-1, 9089ffc5, owner decision Q5): `Can`, `Hidden` and `Disabled` refuse every route an action registers. Checked for the routes this section touched: the bulk callback (the selection limit runs in the context factory, before `refuses`; `TestBulkActionHiddenFnRefusesItsCallback`) and menu actions over any model (`TestHiddenMenuActionRefusesItsCallback`; S3-4 goes through the same `Callback`). The second half of SC-11 (the button still shows for a user `Can` refuses) is INPUT below. | FIXED (S2-1) |
| S3-7 | P3 | core/attributes/shortcuts/shortcuts.go `ToJavaScript`, `NewShortcut` | `ToJavaScript` (exported, unused by the framework) emits a window listener with the old matching: it fires while typing in fields and ignores extra modifiers. `NewShortcut` drops an unknown modifier silently (`"Crtl+S"` becomes a plain `S`, which then fires on every s outside fields) and accepts key names that never match (`Space`, `Esc`, `Ctrl++`). Sketch: remove `ToJavaScript` at the next breaking release (or emit the directive's checks), and have `NewShortcut` log unknown modifiers and map the common key aliases. | FLAG |
| SC-9 | P3 (security-adjacent) | core/field/components/input_resolvable.go `URL` | `URL()` adds no server rule; see INPUT. | INPUT |

## Regression verification
| ID | Test | Old-code failure |
|---|---|---|
| SC-8 | test/js/shortcut.test.js `a shortcut without Ctrl, Cmd or Alt leaves keys typed into a field alone`, `while a modal is open only the buttons inside it answer shortcuts` (`shortcuts still fire outside fields, and with Ctrl, Cmd or Alt inside them` guards the allowed paths) | `D typed into a text input: the button was clicked`; `a modal is open: the page button behind it was clicked` |
| SC-8 (RV-1) | test/js/shortcut.test.js `a confirmation dialog over a modal form covers the form's buttons` | `the confirmation is open: the modal form's button behind it was clicked` |
| S3-8 (and SC-8, S3-1, S3-2 in the browser) | e2e test/e2e/tests/shortcuts.spec.ts (Chromium, CSP mode; page `/test/city/shortcuts` in test/e2e/server/resources/city.go) | `a plain-letter shortcut fires on the page, not while typing in a field` and `a row action shortcut acts on the focused row only`: `page.waitForResponse: Test timeout of 30000ms exceeded` (no shortcut fires) |
| S3-1 | test/js/shortcut.test.js `a shortcut does not fire when Ctrl, Cmd or Alt is held and it names none of them`, `copying with Ctrl+C on the page leaves a button with the shortcut C alone` | `Ctrl+C (copy) on Windows matched the shortcut C`; `Ctrl+C clicked the button` |
| S3-2 | test/js/shortcut.test.js `a row action's shortcut acts on the focused row only` | `no row has focus: one key press clicked the action on rows 1,2,3` |
| S3-2 (RV-6) | test/js/table_selection.test.js `a row action shortcut on the focused row takes its key before the table search` | `the row action's key was typed into the table search` |
| S3-2 (RV-9) | test/js/table_selection.test.js `an inert row action leaves its key to the table search` | `aria-disabled: the key went nowhere (search "")` |
| S3-2 (page shortcuts) | test/js/table_selection.test.js `a page shortcut takes its key before the table search` | `the page shortcut's key was typed into the table search` |
| S3-5 | view/blocks `TestButtonWithoutAShortcutKeyRendersNoHint` | `shortcut "" rendered a hint or a binding: <button … data-shortcut-key="" … x-shortcut>export<kbd … data-shortcut-hint></kbd></button>` (and `"Ctrl+"`) |
| SC-5 | core/rules `TestStepAcceptsLargeMultiplesOfASmallStep`; core/form `TestStepsCountFromTheMinimum` (new cases: a number input with the default step) | `StepFrom(0, 0.01) refused 1234567.89: Must be a multiple of 0.01` (also -1234567.89, 1234567.890, and from 0.5); form: `Amount=1234567.89: status 422 ...; want 200` |
| SC-1 | core/rules `TestLengthAndCountRulesCountWhitespace`, `TestArrayMinimumsCountOnlyFilledEntries`; core/form `TestLengthRulesRefuseLongWhitespaceValues` | `MaxLength(5): 50 spaces: accepted` (and tabs, `MinLength(3)` two spaces, `ExactLength` line breaks, `LengthBetween`, `ArrayMaxCount`/`ArrayCountBetween` ten blanks); form: `Code="…50 spaces": status 200, stored {ID:1 Code:…}; want 422`; RV-7: `ArrayMinCount(2): two blanks: accepted` |
| S1-12 | core/form `TestUploadRefusalShowsOnlyValidationMessages` | `an internal error: status 400, body "invoice lookup: dial tcp 10.0.0.5:5432: connection refused"; want 400 "Bad request"`; `a wrapped validation message: body "invoice rule: Only one invoice per order"` |
| SC-13 | core/table `TestBulkActionRefusesAnOversizedSelectionBeforeLookingRowsUp` (`TestBulkActionSelectionLimitComesFromTheConfig` is new API) | `1001 selected rows: status 200, 1001 lookups, callback models 1001; want 400 before any lookup` |
| SC-14 | core/rules `TestRuleMessagesSpellTheirArguments` | `Digits(3): message "Must be exactly %!s(int=3) digits"`; `TimeAfter: message "Must be after 2026-03-01 14:30:00 +0000 UTC", want "Must be after 2026-03-01 09:30"` (and the other four date rules) |
| S3-3 | core/form `TestHiddenFieldsDoNotBlockTheSave`, `TestHiddenRepeaterRowFieldKeepsItsRules` | hidden Required/MinLength field, field in a hidden or disabled fieldset: `status 422, stored {ID:1 Code:A1 Note:…}; want 200 with Code B2 and Note … kept`; RV-15 (at e577d856): `status 200, stored {… Items:[{ID:11 Code:TOOLONG}]}: the hidden row field's refused value was saved` |
| SC-6 | core/rules `TestAcceptedAndDeclinedRefuseAnEmptyValue`; core/form `TestAcceptedRuleRefusesAnEmptyAnswer` | `Accepted accepted []` (nil, `[""]`, `["  "]`, and Declined); form: `Code="": status 200, stored {ID:1 Code: Note:}; want 422` |
| SC-7 | core/rules `TestCustomRuleOnAnotherModelFailsTheFieldWithoutPanicking` | `a rule for another model: panicked: interface conversion: ctxRules.ICtxRule is *ctxForm.Field[…TestStruct], not *ctxForm.Field[…otherTestModel]` (also inside Bail, nil context); `no callback: error no validation callback provided for custom rule` |
| SC-10 | core/blocks `TestButtonConcreteCopyKeepsEveryField` | `copy {… IsHTMLLinkBool:false …} differs from the original {… IsHTMLLinkBool:true …}` |
| SC-2 | core/rules `TestEmailRefusesDisplayNameForms` | `accepted "Bob <bob@example.com>"` (and `"Bob" <…>`, `<…>`, a comment, a leading space) |
| SC-3 | core/rules `TestNumberRulesRejectHexadecimalFloats`, `TestDecimalsCountsPlacesAnExponentAdds`, `TestDigitsTakesOnlyZeroToNine` | `Numeric accepted "0x1p4"` (every number rule); `Decimals(2) accepted "1e-10"`, `Decimals(2) refused "1.5e1"`; `Digits(3) accepted "１２３"` (and ١٢٣, ۱۲۳, १२३) |
| SC-4 | core/field/components `TestInputPatternMatchesTheWholeValueLikeTheBrowser`; core/rules `TestRegexLogsAnInvalidPattern` | `Pattern([0-9]+) accepted "abc1def", which the browser refuses` (and PatternFn); `Pattern twice: 2 server rules`; `an empty Pattern left 1 server rules`; `logged []; want each invalid pattern logged once` |
| S3-4 | core/action/actions `TestPanelMenuActionOverAModelRendersAndRunsItsCallback` | `status 500, body "Something went wrong", callback ran false`; `rendering the menu action panicked: runtime error: invalid memory address or nil pointer dereference` |

## Review
- RV-1 (7871d4ed) OK with a P3 note (a covered modal's buttons still answered behind a confirmation): fixed in eb2bd5b5.
- RV-2 (25e07010), RV-3 (ce57ccf3), RV-4 (d83a028d), RV-5 (eb2bd5b5) OK.
- RV-6 (d6330f2b) OK with a P3 note (type-to-search took a focused row's shortcut key): fixed in 6a2a0c96.
- RV-7 (2d0b7782) OK with a P3 note: counting whitespace entries also let `[" ", "\t"]` meet `ArrayMinCount(2)`, while
  `Required` treats whitespace as missing. Fixed in 95a4c6b7 (minimums count non-blank entries, maximums every non-empty one).
- RV-8 (974a7b1d) OK with a P3 note: field rules (`Rules`, `Custom`) still show any error's text as the field message
  (core/field/rules.go). INPUT below.
- RV-9 (6a2a0c96) OK with a note: an `aria-disabled` or hidden row button's key went nowhere. Fixed in 30367636.
- RV-10 (0dc01477), RV-11 (9a96163f), RV-12 (dfc3d841), RV-13 (dacb815b), RV-14 (30367636) OK.
- RV-15 (e577d856) P2, blocking: skipping a hidden repeater row field's rules let a value refused while the field was
  shown be saved once it was hidden (rows are saved whole from the draft). Fixed as the reviewer's option (a) in
  ac2fa263 (row and repeater paths keep their rules); the reviewer's probe is `TestHiddenRepeaterRowFieldKeepsItsRules`.
  The same gap for disabled and read-only row fields predates this section: S3-6 (FLAG, option (b)).
- RV-16 to RV-29 OK (RV-25's breaking note is in Breaking changes: a non-browser client relying on the unanchored
  `Pattern` match is refused).
- RV-30 (ac2fa263) OK, closes RV-15, with a UX note (a refused hidden row field answers 422 on a field the user
  cannot see); added to S3-6, whose option (b) fixes both.
- RV-31 (4ecd4bac) OK: the reviewer ran the e2e spec fixed (4/4) and with the two JS files reverted (2/4, the same
  timeouts). RV-32 (3928b19a) OK. Every commit up to 3928b19a has an OK verdict.
- Suspects: SC-1 to SC-14 are all answered in Findings (SC-9 and SC-11's second half are INPUT).

## Breaking changes
| Change | Migration |
|---|---|
| A keyboard shortcut without Ctrl, Cmd or Alt no longer fires while the focus is in a field, and no shortcut outside the topmost open modal fires while one is open. | Give a shortcut that must work while typing a Ctrl/Cmd or Alt modifier. |
| A shortcut no longer fires when Ctrl, Cmd or Alt is held and it does not name that modifier (`Shortcut("C")` ignores Ctrl+C). | Name the modifier: `Shortcut("Ctrl+C")`. |
| A row action's shortcut acts only on the row that has focus (clicked or reached with the arrow keys), not on every row; on that row it takes its key before the table's type-to-search. | None. |
| Length rules (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`) and maximum counts count a value of only whitespace; only `""` is skipped. | None, unless an optional field relied on spaces passing `MinLength`: clear the field instead. |
| `rules.NewValidationError` returns `*rules.ValidationError` (still an `error` with the same text). An upload refused by a `FileRule` shows the rule's message only when it is a `ValidationError` (wrapped or not); any other error answers "Bad request". | Return `rules.NewValidationError(message)` from a `FileRule` for a message the user should see. |
| A bulk action selecting more than `config.BulkActionMaxSelection` rows (1000 by default) answers 400 without running. | Raise `BulkActionMaxSelection` if users act on larger selections. |
| Date rule messages name their bound as the field's wall-clock time (`2026-03-01 09:30`, or `2026-03-01` at midnight) instead of Go's default format. | Tests matching the old message text need the new format. |
| A hidden field, or one under a hidden or disabled layout, no longer fails a save (outside repeaters). | None; a check that must hold whatever is shown belongs in the form's action or a visible field. |
| `Accepted` and `Declined` fail an empty or missing value. | None for switches; make the rule conditional (`AcceptedFn`) where an empty answer is allowed. |
| `Email` refuses a display name, angle brackets or a comment around the address. | None. |
| Number rules refuse hexadecimal floats; `Decimals` counts the places an exponent adds (and accepts `1.5e1`); `Digits` accepts 0-9 only. | None. |
| `Input.Pattern`/`PatternFn` match the whole value on the server, as the browser does, and a later call replaces the earlier rule. | A pattern meant to match part of the value needs `.*` around it (the browser already required that; only a non-browser client relying on the old server match notices). |
| A shortcut without a key (`ShortcutFn` returning `""`) renders no hint and no binding. | None. |
| With `CSPMode`, keyboard shortcuts now fire (they never did). | None; check that each shortcut is wanted. |

## INPUT
- **RV-8: what a field rule's error shows.** A rule's (or `Custom`/`ValidateFn`'s) error text is the field's message
  (`RunFieldValidation` shows `err.Error()`), so a custom validator that returns a wrapped driver error shows it in the
  form. Uploads now show only `rules.ValidationError` (S1-12). Options: (a) keep, and document on `Custom`/`Rules` that
  the error text is shown to the user, so wrap internal failures (`rules.NewValidationError(i18n.T(ctx,
  "validation.general"))` and log them); (b) show only `rules.ValidationError` everywhere, logging anything else and
  showing `validation.general` (breaking: every `errors.New("Name taken")` in a custom rule would read "invalid");
  (c) show plain errors (`errors.New`, `fmt.Errorf` without `%w`) and hide wrapped ones (a heuristic). Recommendation:
  (a) now, since custom rules are written with `errors.New`; revisit (b) with a typed helper for messages if leaks are
  seen in practice.
- **SC-9: `Input.URL()` adds no server rule.** It only sets `type=url`; a crafted post stores `javascript:alert(1)`
  (which the browser's `type=url` also accepts), and `core/rules` has no URL rule. Templates escape `href` through
  `templ.URL`, so the risk is app code building links, redirects or `hx-get` from the value. Options: (a) add
  `rules.URL(schemes...)` (absolute URL with a host; default schemes http and https) and attach it in `URL()` as
  `Email()` attaches `rules.Email()`, with `URLSchemes(...)` to widen; (b) the same rule refusing only script-capable
  schemes (`javascript:`, `data:`, `vbscript:`) and otherwise accepting what the browser accepts; (c) add the rule
  without attaching it, and document. Recommendation: (a); it changes what a `URL()` field accepts (for example
  `mailto:` and `ftp:` links), hence INPUT.
- **SC-11 (second half): a refused action's button still shows.** Routes refuse a user `Can` refuses (S2-1), but the
  button renders and answers 403 when clicked. Options: (a) hide the button when `Can` refuses, which needs `Can`
  evaluated with the button's context (the same type as the routing context for page, panel and general actions; row
  and bulk actions build it from the row or selection); (b) render it disabled; (c) keep, and document that `Can`
  guards routes and `HiddenFn` hides. Recommendation: (a) where the contexts match, as Filament hides unauthorized
  actions; (c) for bulk actions, whose `Can` needs the selection.

## Left to do
Nothing in this section's scope: every item is FIXED, FLAG, INPUT or ACCEPTED above. Open for the owner: INPUT RV-8
(what a field rule's error shows), SC-9 (`URL()` server rule) and SC-11's second half (the button of a refused
action); FLAG S3-6 (locked repeater row fields save their draft value; a hidden one's refusal is invisible), SC-13b,
SC-13c, SC-14b, S3-7.

## Checks run
- `npm run test:js`: 380 passing at 4ecd4bac.
- Chromium e2e `shortcuts.spec.ts`: 4/4 at 4ecd4bac (bundle built locally, not committed); 2/4 with the old directive
  registration.
- Full `core/form` suite with the RV-15 fix (ac2fa263): clean (`-gcflags=-c=1`).
- At 3928b19a (the tip before this notes commit): `go build ./...` and `go vet ./...` clean; `TZ=UTC go test -count=1`
  clean over core/rules, core/field/..., core/action/..., core/blocks/..., core/table/..., core/net, config, i18n/...,
  core/context/..., core/attributes/..., view/..., core/panel, core/layout/..., test/e2e/server and core/form/...;
  `TZ=America/Toronto` clean over core/rules, core/context/..., core/field/... and core/form/....
- Chromium e2e at 3928b19a with a locally built bundle (not committed): shortcuts, table, form, modal_form and
  repeater specs 57 passed, 1 failed: `form.spec.ts:114`, the known CSP baseline failure (fails on main).
- Full `core/form` suite with S3-3 and SC-6 (before RV-15): clean; `core/field/...`, `core/rules`, `core/table/...`,
  `view/...`, `core/action/...`, `core/blocks/...`, `core/net`, `config`, `i18n/...`, `core/context/...` clean under
  `TZ=UTC`; `core/rules` under `TZ=America/Toronto`.
- `core/form` test compiles: `-gcflags=-c=4` was OOM-killed at 13.8 GB; `-c=1` takes about 15 minutes; `-c=2` fits
  (about 12.8 GB peak) and takes about 10.
