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

## Regression verification
| ID | Test | Old-code failure |
|---|---|---|
| SC-8 | test/js/shortcut.test.js `a shortcut without Ctrl, Cmd or Alt leaves keys typed into a field alone`, `while a modal is open only the buttons inside it answer shortcuts` (`shortcuts still fire outside fields, and with Ctrl, Cmd or Alt inside them` guards the allowed paths) | `D typed into a text input: the button was clicked`; `a modal is open: the page button behind it was clicked` |
| S3-1 | test/js/shortcut.test.js `a shortcut does not fire when Ctrl, Cmd or Alt is held and it names none of them`, `copying with Ctrl+C on the page leaves a button with the shortcut C alone` | `Ctrl+C (copy) on Windows matched the shortcut C`; `Ctrl+C clicked the button` |

## Review

## Breaking changes
| Change | Migration |
|---|---|
| A keyboard shortcut without Ctrl, Cmd or Alt no longer fires while the focus is in a field, and no shortcut outside an open modal fires while it is open. | Give a shortcut that must work while typing a Ctrl/Cmd or Alt modifier. |
| A shortcut no longer fires when Ctrl, Cmd or Alt is held and it does not name that modifier (`Shortcut("C")` ignores Ctrl+C). | Name the modifier: `Shortcut("Ctrl+C")`. |

## INPUT

## Left to do
- SC-5, SC-1, S1-12, then SC-13, SC-14, SC-6, SC-7, SC-9, SC-10, SC-2, SC-3, SC-4.
- Check: a row action's shortcut is rendered on every row's button, so one keystroke clicks every row.

## Checks run
- `npm run test:js` (375 passing) after 25e07010.
