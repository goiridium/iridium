# Section 2 notes: network, sessions, auth, notifications

Branch `audit/s2-network`, based on `audit/hardening` @ `905266b` (section 1 complete). Implementer notes; the
reviewer's verdicts and suspects are in the pair's `review.md` (`audit-notes/pair/sec2/review.md` when the lead copies
it in) and answered under Review below. Items pulled in from other sections keep a note of where they came from.

## Files read
| File | Status | Note |
|---|---|---|
| core/action/actions/action_resolvable.go | Full | Callback, Can, ModalForm, Hidden/Disabled, Copy |
| core/action/actions/action_resolvers.go | Full | context factories for every action kind |
| core/action/actions/action_routing.go, interfaces.go, modal.go, action_concrete.go | Full | |
| core/action/actions/menu_action_resolvable.go, menu_action_resolvers.go, menu_action_concrete.go | Full | |
| core/action/traits/actionable.go | Full | |
| bootstrap/registry.go | Partial | RegisterAction, action context factories |
| core/form/form_resolvable.go | Partial | NewFormResolvable, NewModalFormRegisterable, SetSlug, RegisterRoutes |
| core/form/form_net.go | Partial | RegisterRoutes, RunRoute, RunLiveCallback |
| core/table/table_definition.go | Partial | Click/DoubleClick modal forms |
| core/table/table_resolvers.go | Partial | ResolveBulkActions, ResolveHeaderActions |
| core/table/action/table_actions.go, core/page/page_actions.go | Full | |
| core/context/ctxTable/*.go, ctxAction/action.go, ctxPanel/*.go | Full | |
| core/blocks/button_resolvable.go, button_resolvers.go; core/tools/resolver.go | Partial / Full | Hidden/Disabled resolution |
| network/wrapper/*.go | Full | |
| network/routes/routes.go, route.go | Full | |
| core/driver/gormdriver/driver.go | Full | |
| core/driver/slicedriver/driver.go | Partial | Delete, idAssigned, WithGlobalQuery |
| core/driver/drivertest/suite.go | Partial | structure, CRUD and Delete cases |
| core/interfaces.go | Full | |
| Section 2 file list (`pair/sec2/files.txt`) | Full (reviewer) | the reviewer read every file in the list; see its SEARCH line |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S2-1 | P1 (security) | core/action/actions/action_resolvable.go `Callback`, `ModalForm` | (From sec3 SC-12, with owner decision Q5.) An action's `Can` guarded only its callback route. The routes `ModalForm` registers (the form's fill, refresh, live, action and upload routes and its fields' own actions) never consulted it: a user the action refused could open the modal form, submit it and have the form's Action run ("Refund" with an amount, "Change role" on a row). `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` refused nothing. Every route an action registers now builds the action's context from the request and answers 403 `errors.forbidden` when `Can` refuses or the button is hidden or disabled for that request; a row action's check sees the route's record, a bulk action's HiddenFn gets the table context its button renders with. | FIXED 9089ffc5 |
| S2-2 | P1 (data loss) | core/driver/gormdriver/driver.go `Delete`; core/action/actions bulk callback | (From sec5 SC-1.) `GormDriver.Delete` with no models, or with a model whose ID is zero, on a driver scoped by `WithGlobalQuery` (a tenant) deleted every row in the scope and returned nil: GORM adds no key condition for zero keys and the scope's WHERE stopped it refusing an unconditional delete. A nil model panicked. `Delete` now builds the key condition itself and refuses (error, nothing deleted) a keyless model or a call with no model; the slice driver follows the same contract; the shared suite (`drivertest`) checks both drivers unscoped and scoped (`RunScopedSuite`). The bulk action callback, the natural caller with an empty selection, now answers 400 when no row is selected. `Update` and `Upsert` checked: `Update` uses an explicit `pk = ?` per model (a zero ID matches nothing and errors), `Upsert` inserts. | FIXED 8bf94191, 8982a65b |

## Regression verification
| ID | Test | Old-code failure |
|---|---|---|
| S2-1 | core/action/actions `TestActionCanGuardsEveryModalFormRoute`, `TestHiddenOrDisabledActionRefusesItsRoutes`, `TestModalFormFieldActionsAnswerToTheActionsCan`, `TestRowActionModalFormChecksCanAgainstTheRecord`, `TestBulkActionHiddenFnRefusesItsCallback`, `TestHiddenMenuActionRefusesItsCallback` (`TestTableClickModalFormStillOpens` guards the allowed path) | `GET /refund/modal/form for a user Can refuses: status 200`; `submit for a user Can refuses: status 200, form Action ran 1 time(s)`; `Hidden: POST callback route: status 200, callback ran true`; `POST /refund/modal/actions/search/Name ...: status 204`; `open the modal for a record Can refuses: status 200`; `hidden=true: status 200, callback ran true` |
| S2-2 | core/driver/drivertest `RunScopedSuite` (`TestGormDriver_ScopedSuite_SQLite`, `TestArrayDriver_ScopedSuite`) and `DeleteWithoutKeys` in `RunBehaviouralSuite`; core/action/actions `TestBulkActionRefusesAnEmptySelection` | GORM scoped: `delete of no models removed 3 of 4 records` (err nil), `delete of a model without an ID removed 3 of 4 records`; `only nil models`: `panic: reflect: call of reflect.Value.Field on zero Value`; slice: `a saved model and one without an ID ... removed 1 of 4 records` with no error; bulk: `bulk action with ids []: status 200, callback ran true` |

## Review
(Answers to the reviewer's RV and SC items, as they are handled.)

## Breaking changes
| Change | Migration |
|---|---|
| An action's `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` now refuse its routes (callback, modal form and the form's field actions) with 403 for the requests they apply to, and `Can` now guards the modal form's routes too (owner decision Q5). | None unless something posted to a hidden or disabled action on purpose (a script, or a shortcut on a hidden button): keep the action visible and guard it with `Can`, or give that logic its own route. |
| `IDriver.Delete` returns an error, deleting nothing, when a model has no ID or when it is given no (non-nil) model; the slice driver used to skip keyless models and accept an empty list. | Skip the call when there is nothing to delete; check the error. |
| A bulk action's callback route answers 400 (`errors.bad_request`) when the request selects no row. | None; the table only offers bulk actions for a selection. |

## INPUT
(None yet.)

## Left to do
Order from the lead (SCOPE "Implementer order" plus additions): SC-1, SC-4, sec5 SC-5 (AppKey length), SC-7, SC-3; SC-6,
SC-13, SC-8, SC-2; owner decisions FST-11 (Q8) and S1-4 (Q9); AUDIT.md flags S3, S5, SSE1, MW1, NT1; the P3 suspects
(SC-5, SC-9 to SC-12, SC-14, SC-16, SC-17).

For section 3: the rendered button of an action `Can` refuses is still shown (sec3 SC-11, second half); hiding it would
need `Can` evaluated with the button's context, a visible UX change to decide there.

## Checks run
- `go build ./...`; `go vet` on the touched packages.
- `TZ=UTC go test -count=1 -p 2` on `./bootstrap/... ./core/action/... ./core/table/... ./core/page/... ./core/panel/...
  ./core/widget/... ./core/resource/... ./test/integration/... ./core/driver/...`: clean.
