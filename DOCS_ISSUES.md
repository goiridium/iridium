# Issues found while rewriting the docs

These issues came up while the docs (`iridium-specs`) were rewritten against Iridium `a227f6a3185e`. Each one has been
checked again at iridium-core `main` @ `93912ed6c`, which is 143 commits newer. All file:line references are at
`93912ed6c`.

**Status:**
- **Confirmed:** reproduced at HEAD with code (an HTTP-level Go test against a panel, a direct call, or a real
  browser).
- **Present in code:** read at HEAD, not run.
- **Fixed at HEAD:** listed under [Already fixed](#already-fixed).

**For the agent fixing these.** Follow MAINTAINING.md:
- **Commits:** one fix per commit, each with a regression test that fails on the old code.
- **Findings:** record each one in AUDIT.md under its area prefix (`FM` forms, `T` tables, `F` filters, `BR`
  browser, `RU` rules, ...) with `FIXED <commit>`.
- **Docs:** update `docs/`, AGENTS.md and the builder's doc comment in the same commit.
- **Generated files:** regenerate `*_templ.go`, builder blocks and `static/assets`; never hand-edit them.
- **Product decisions:** items marked **INPUT** need the owner's decision first.
- **Tailwind:** Tailwind scans untracked Markdown too. Delete this file, or keep it out of the tree, before
  `npm run build`, and check the CSS diff.

**Repro code** (scratch, may be gone; each entry has enough to rebuild it) is in
`/private/tmp/claude-501/-Users-asosick-dev-business-iridium-specs/02d4e572-4dc1-4b34-8224-c0ce66009d96/scratchpad/issues/sandbox/`
(`repro`, `reproA`, `reproB`, `reproC`, `reproF`, `reproT`):
- It is a Go module with `replace github.com/iridiumgo/iridium => <iridium-core>`.
- `harness_test.go` renders a panel page with `httptest` and posts the form the way `form_state.js` does: it skips
  `data-iridium-structural-trigger` controls and sends `_iridium_meta`. A live request is the same post sent to
  `/form/live` with an `X-Iridium-Field` header.

IDs are `D<n>`; `(docs #n)` is the number in the docs agents' original list.

---

## Status at v0.1.0-alpha.9 (2026-10-13)

The owner's decisions on every INPUT item are in `../.worktrees/DOCS_ISSUES.md` (the marked copy) and in AUDIT.md.
Everything in the "still open" list below is fixed or decided in alpha.9, except **D6** (GORM `Update` and associations:
under review on a separate branch). **N1–N12 below were not in the marked copy**, so they haven't been looked at yet.
N1 (chart colours) is confirmed still broken in alpha.9 (the built CSS defines only `--color-chart-1`).

## Status at v0.1.0-alpha.8 (re-checked 2026-10-12 while updating the docs)

**Fixed:** 88 of the 106 entries have a FIXED record in AUDIT.md for alpha.7 (search AUDIT.md for "Docs rewrite <id>"),
and the docs agents re-verified the behaviour page by page against alpha.7. alpha.8 then made an action's own
Attributes win over the ones that run it (AC18; the old Q23 difference). D20 was fixed earlier (alpha.6). The entries
below keep their original text for history; treat this section as current.

**Still open (verified at alpha.7/8):**
- **D3:** a custom field that posts nothing still fails the submit (no missing-value case for `CustomConcrete` in `core/form/form_state_transport.go:1291-1316`).
- **D6:** GORM `Update` saves no associations; the returned record is reloaded without relationships. INPUT.
- **D9:** custom fields still render no chrome, and `Live()` isn't wired.
- **P1:** a panel at the root still loops (`core/panel/panel_resolvable.go:459`). INPUT: support it, or panic clearly.
- **P5:** `NavSideFullyCollapsible` still does nothing.
- **P11:** toasts can cover page-header actions (the docs point to `NotificationPosition`).
- **Q9:** `Lang` must run before `Spa`. INPUT.
- **Q15:** the iridium-icons v1.0.9 API inconsistencies.
- **Q31:** wizard steps render no grid. INPUT.
- **Q34 (second half):** there's no "no colour" value. INPUT.
- **Q39:** names that don't bind are dropped silently.
- **Q40:** the form-state rejection reason is only logged at debug (`core/form/form_state_transport.go:265`).
- **Q42:** duplicate field names at one level: the second silently replaces the first (`core/form/root.go` `populateNode`).
- **Q43:** apps can't be built in parallel tests.
- **Q44:** `Halt` can't be told apart from a validation failure (both 422 with `X-Iridium-Validation`). INPUT.
- **FM125 listing:** files the user can't see are still listed by name. INPUT.
- **Wizard aliases:** `FormWizard`/`WizardStep` still aren't generated ("Coming after V1"); the docs ship helpers.
- **Q38:** `CanAccess` contexts differ by page type. Documented as is; INPUT whether `TablePage`'s `*context.Context` is intended.

**New, found while updating the docs to alpha.7:**
- **N1. Chart colours collapse to one (medium).** `static/js/components/apex_chart.js:49` reads `--color-chart-1..5`, but the
  built `static/assets/css/iridium.css` only defines `--color-chart-1`: Tailwind v4 drops theme variables no utility uses,
  though `static/iridium.css:214-218` declares all five. Every series/slice uses chart-1 (the WG14 fix doesn't reach the
  shipped CSS). Fix: read `--chart-N` in the JS, or `@theme static`. The docs show a CSS workaround; the pie example is
  registered but not embedded until this is fixed.
- **N2. `DefaultScreenSize` is copied when a page is built (low)**: `core/page/panel/panel_page_resolvable.go:90`
  `NewPanelPage`. Same class as P4/P14/FM138, left unfixed.
- **N3. Typed-gate asserts are swallowed in development (low)**: `bootstrap/auth/gate/gates.go:202-206` `runGate` recovers
  panics, so a `DefineTypedGate` type mismatch (asserts at `gates.go:46/52/89/99/105`) just denies, with no log, even in
  development; `policy.Check` (`policies.go:107`) likewise.
- **N4. A SelectColumn needs `UpdateUsing` to be editable at all (low, comment).** `select_column_resolvable.go:265`; its
  default "update" authorization is never asked without it, and with no update policy/gate every select column is
  read-only ("No authorization defined"). Say so in the comments if intended.
- **N5. Infinite-scroll pages answer the generic error (low):** `core/table/table.go:135` `HandleTableRows` doesn't use
  `tableErrorMessage`, so in development the cause shows on filter/search but not on infinite-scroll pages. Also: the
  startup filter check only runs for tables with a fixed driver, not `DriverFn`.
- **N6. A live-hook `Halt` toast is titled "Action failed" (low)**, though no action ran.
- **N7. An array-overflow post logs three times per submit without the field name (low)**: "number of post form array values
  is larger than array capacity".
- **N8. A file upload can't be made non-deletable statically (low; API):** `Deletable()` only sets the default (true); only
  `DeletableFn(...false)` turns it off (`core/field/components/file_upload_resolvable.go:158-167`). Consider
  `Deletable(false)`/`NotDeletable()`.
- **N9. `Number()` on a float field (low; docs/API):** its comment says typed callbacks take `int` while the stored value
  keeps decimals (`input_resolvable.go:96-101`). Infer the type, or document it as integer-only.
- **N10. Repeater `Collapsible` comment (low):** "...down to a header summary", but a folded card shows only its toolbar.
- **N12. A multiple file upload stays string-typed (low; same class as D4).** `FileUploadResolvable.Multiple()`/`MultipleFn`
  keep `Val` = `string` (`core/field/components/file_upload_resolvable.go:86-95`), unlike select/radio `Multiple` (`[]string`),
  so a typed `AfterStateUpdated`/`DefaultValue`/`Get[T]` sees only the first file. The docs (forms/field_types.md) tell
  users to use the Arr variants. Consider returning a `[]string`-typed field, as select/radio do.
- **N11. Override chaining (low; INPUT):** there's no `OverrideContextFactory`, and `ViewFor`/`StaticViewFor` return the
  registered view, not a previous override, so two overrides of one key can't chain.

## High

### D1. Policy dispatch through `MethodByName` turns off method dead-code elimination, so binaries grow by tens of MB (coordinator report)
- **Severity:** high (binary size, every app that reaches it)
- **Status:** Confirmed
- **Where:** `bootstrap/auth/policy/policies.go:94-97`. `CallPolicyMethod` calls `reflect.Value.MethodByName(capitalize(ability))` with a non-constant name. When the linker sees a `MethodByName` with a non-constant argument, it keeps every exported method of every reachable type.
- **How apps reach it:**
  - `gate.check` (`bootstrap/auth/gate/gates.go:170`) calls `CallPolicyMethod`.
  - Inside Iridium, the only caller is `SelectColumn`'s default `AuthorizeUsing` (`core/table/column/components/select_column_resolvable.go:49`, `gate.Can(ctx, "update", ctx.Model)`).
  - Any app that calls `gate.Can`/`gate.Allows` is affected too.
- **What happens:** a minimal panel with one slice-driver table, built with and without one
  `NewSelectColumnResolvable[Row]("Status")` column (`-ldflags='-s -w'`):

  | Build | Without | With | Change |
  |---|---|---|---|
  | darwin/arm64 | 13.0 MB | 18.1 MB | +39% |
  | js/wasm | 22.4 MB | 34.0 MB | +52% |
  | text symbols | 11,906 | 21,346 | |

  `policy.CallPolicyMethod` and `reflect.Value.MethodByName` appear only in the second binary. The docs sandbox (a larger app, wasm) measured 53.8 MB, going to 116.7 MB.
- **Expected:** authorisation shouldn't cost the app its dead-code elimination.
- **Fix:** replace reflective dispatch with explicit dispatch, for example:
  - policies register `map[string]func(ctx, args...) auth.Response` per ability, or implement `Can(ctx, ability string, args ...any) auth.Response`;
  - or a type switch on small per-ability interfaces (`interface{ Update(ctx, model) auth.Response }`) for the standard abilities (`viewAny`, `view`, `create`, `update`, `delete`, ...).

  This is a breaking change for apps' policy types: add a line to AUDIT_MIGRATION.md. Add a size regression check, e.g. a test that builds a tiny app and asserts `reflect.Value.MethodByName` isn't in `go tool nm`.

### D2. A field callback that reads its own value without validating overflows the stack (docs #3)
- **Severity:** high (kills the process)
- **Status:** Confirmed
- **Where:** `core/form/lifecycle.go:1640-1670` (`createFieldLevelContext` → `getArrFn`). The re-entry guard at `:1655`
  only covers validating reads (`validate && flm.activeValidations.Contains(...)`). `GetRaw`/`GetRawArr` (and the
  alias `GetRaw[T]`) call `ResolveTargetNoValidation` (`:1663`), which resolves the field again, which runs the same
  callback, and so on.
- **What happens:** `fatal error: stack overflow` when the page renders. It can't be recovered, so the whole server
  goes down.

  ```go
  components.NewCustomResolvable[M]("Color").ComponentFn(func(ctx *ctxForm.Field[M]) templ.Component {
      v, _ := ctx.GetRaw("Color") // own path
      return templ.Raw("<p>" + v + "</p>")
  })
  // likewise: NewInputResolvable[M,string]("Name").LabelFn(func(ctx) string { v, _ := ctx.GetRaw("Name"); ... })
  ```

  `ctx.Get("Name")` (the validating read) from the same callbacks renders fine.
- **Expected:** reading your own value from your own callback returns the current state, as the validating path
  already does.
- **Fix:**
  - Track the paths currently being resolved, for both validating and non-validating reads.
  - On re-entry, return `flm.displayStateValues(targetNode)`.
  - Add a depth cap as a backstop so a cycle between two fields (A reads B, B reads A) returns an error instead of
    overflowing.

### D3. A custom field that posts nothing under its name makes every submit fail (docs #4)
- **Severity:** high
- **Status:** Confirmed
- **Where:** `core/form/form_state_transport.go:1289-1315`. The per-component missing-value policy has cases for
  switch, radio, select, time and upload, but none for `*components.CustomConcrete`. So a custom field's omitted
  control is refused at `:504-507` (`editable_control_omitted` → `FailureInvalid`).
- **What happens:** the submit answers 400 "This form can no longer be continued. Reload it to continue." and the
  log shows `form action resolve failed`. Variants tried:

  | Custom field | Result |
  |---|---|
  | `.Component(templ.Raw("<p>display only</p>"))` | 400 |
  | two radios `name="Color"`, none selected | 400 |
  | the same with `.ReadOnly()` (or `Disabled()`) | 200, action runs |
  | an `<input name="Color">` | 200, action runs |

  An unselected radio group or an unchecked checkbox inside a custom component is normal HTML, so this breaks
  ordinary custom inputs, not only display-only ones.
- **Expected:** an omitted custom control is treated as empty, as radios and selects are, or kept.
- **Fix:**
  - Add a `case *components.CustomConcrete:` with `parameters["missing"] = "empty"`.
  - If custom fields should be able to hold several values, also set `parameters["multiple"]`. A builder option
    (`Multiple()`) would be needed, because the server can't know whether a custom component posts several values.
  - Consider `missing = "retain"` for a custom field whose component renders no control. This is **INPUT**: which
    default.

### D4. `MultipleFn` keeps single-value typing, and a typed `AfterStateUpdated` drops the other selections (docs #8)
- **Severity:** high (silent data loss)
- **Status:** Confirmed
- **Where:**
  - `core/field/components/select_resolvable.go:107-118`: `Multiple()` re-registers resolvers and clones to
    `SelectResolvable[T, []string]`, but `MultipleFn` only sets the flag and keeps `Val`.
  - The same split is in `radio_resolvable.go:89-99`.
- **What happens:**

  ```go
  components.NewSelectResolvable[M, string]("Tags").Options(abc).
      MultipleFn(func(*ctxForm.Field[M]) bool { return true }).Live().
      AfterStateUpdated(func(s string, ctx *ctxForm.Field[M]) (string, error) { return s, nil })
  ```

  1. The page renders a multi-select.
  2. A live change posting `Tags=a&Tags=b` runs the hook with `s == "a"`.
  3. The response re-renders the field with only `a` selected (hidden input `value="a"`), so `b` is lost.

  Without the hook, a submit does save `[a b]`. Typed `DefaultValue`, `Get[T]` and other typed callbacks also see only
  the first value.
- **Expected:** the same behaviour as `Multiple()` when the callback returns true.
- **Fix:** the type can't change at runtime, so do one of these:
  - Make `MultipleFn` return `*SelectResolvable[T, []string]` (clone as `Multiple()` does). This is a breaking
    signature change: add a line to AUDIT_MIGRATION.md.
  - Refuse (assert) a typed scalar hook on a `MultipleFn` field.

  The first is the clean option; **INPUT** if the owner prefers to keep the signature.

### D5. FileUpload `Visibility`, `Deletable`/`DeletableFn` and the capture modes are silently ignored (docs #16)
- **Severity:** high for `Visibility`: its doc comment promises access control that isn't enforced. Medium for the
  rest.
- **Status:** Confirmed
- **Where:**
  - **Setters:** `core/field/components/file_upload_resolvable.go:131-139` (`Deletable`/`DeletableFn`) and `:295-299`
    (`Visibility`). They are only copied in `Copy()` (`:315`, `:319`).
  - **Resolver:** `file_upload_resolvers.go:30-40` copies `CaptureBool` but neither of them. `FileUploadConcrete` has
    no such fields.
  - **Load route:** `core/form/lifecycle.go:1565-1571` (`RunFileLoadLifecycle`) loads without a visibility check.
  - **Client:** `static/js/components/file_upload.js:243-244` always sets `allowRemove: !locked`.
  - **Capture:** `config.UserCapture`/`EnvironmentCapture` (`core/field/components/config/file_upload.go:3-12`) are
    unused. `view/core/field/components/file_upload.templ:121-123` renders a bare `capture`.
- **What happens:** with `.Visibility(fn → false)` and `.DeletableFn(fn)`, neither callback is ever called (0 calls).
  The markup is identical with and without them, and the remove button is always shown.
- **Expected:**
  - `Visibility` filters the files listed and refuses the load route.
  - `Deletable` controls the remove button and the server refuses a clear.
  - Capture can be `user` or `environment`.
- **Fix:**
  - Add `DeletableBool` and a per-file visibility check to the concrete.
  - Emit `data-deletable` and have the JS set `allowRemove` from it.
  - Check visibility in the initial file list and in `RunFileLoadLifecycle`.
  - Replace `Capture()` with `CaptureMode(config.FileUploadCapture)` and render `capture={mode}`.
  - Or remove these APIs (breaking; **INPUT**).

### D6. The GORM driver's `Update` doesn't save related records, and returns them wiped (docs #23)
- **Severity:** high (silent data loss in edits of nested and has-many data)
- **Status:** Confirmed with in-memory sqlite
- **Where:**
  - `core/driver/gormdriver/driver.go:400-421`: `Create` (`query.Create(v)`, `:409`) saves associations through GORM's defaults.
  - `driver.go:423-502`: `Update` runs `Select("*").Omit(id).Where(pk).Updates(&cpy)` (`:454`), then reloads with `Find(&reloaded)` (`:477`) without preloads, and does `*item = *r`.
  - Nothing uses `FullSaveAssociations` or `Association(...).Replace`.
- **What happens:** with `Car{Make Make; Lines []Line}`, created through `d.Create` and loaded with preloads:
  1. Rename the car, set `Make.Name = "NewMake"`, edit `Lines[0].Note` and append a line.
  2. Call `d.Update`.

  Only `UPDATE cars SET name=..., make_id=1` runs: `makes` still holds the old name, and `lines` is unchanged (no
  insert, no edit). The returned item has `Make: {ID: 0}` and `Lines: []`.
- **Expected:** consistent with `Create`. Edits to nested and has-many records the form shows persist (repeaters, D7),
  and the returned item keeps its associations.
- **Fix:** **INPUT**: root-only `Update` versus association saving. Either:
  - in a transaction, `Session(&gorm.Session{FullSaveAssociations: true})` for belongs-to and has-one, plus
    `Association(name).Replace(...)` for the has-many relationships the form owns (deletes need it); then reload with
    the same `relationships` preloads;
  - or document `Update` as root-only, give it a hook, and still reload with preloads so the returned item isn't
    wiped.

  Mind the invariants in MAINTAINING.md: a form saves into the record it loaded, and scoped writes need a key
  condition.

### D7. A repeater doesn't register its relationship, so has-many repeaters load empty on edit forms (docs #22)
- **Severity:** high
- **Status:** Confirmed
- **Where:**
  - Relationships come from `BaseFieldResolvable.GetFieldRelationship` (`core/field/base_field_resolvable.go:148-170`):
    the explicit `RelationshipObj`, or the segment before the first `.` (`:163`).
  - Layouts only merge their children's (`core/field/base_form_field_layout_resolvable.go:63`, getter `:107`).
  - `RepeaterResolvable` (`core/field/layout/repeater/repeater_resolvable.go:32-56`) never adds its own name and has
    no `Relationship()`.
  - The form collects them in `core/form/form_definition_resolvable.go:98-107`, and `core/form/form_resolvers.go:326`
    passes them to `GetModelFromRequest`, which preloads them (`core/driver/gormdriver/driver.go:383-394`).
- **What happens:** for `Schema(Input("Name"), Input("Make.Name"), Repeater("Lines").Schema(Input("Note")))`,
  `FieldRelationships` is `{Make}`. With the GORM driver, `Lines` isn't preloaded and the edit form shows no rows.
  - Workaround: `.Relationship(field.Relationship{Name: "Lines"})` on any field inside the repeater.
- **Fix:** override `GetFieldRelationship` on `RepeaterResolvable` to add the first segment of its own path, and add
  `Relationship()`/`RelationshipFn` for an explicit name.

## Medium

### D8. `ctx.Halt` from a live `AfterStateUpdated` answers a generic 500 (docs #2, remaining half)
- **Severity:** medium
- **Status:** Confirmed. The action-hook half is fixed: see [Already fixed](#already-fixed).
- **Where:**
  - `core/form/lifecycle.go:1474-1480`: the hook's error, including a `*HaltError`, returns `nil, err`.
  - `:1497-1499`: `checkHalt` also returns `nil` results.
  - The live route `core/form/form_resolvers.go:655-663` only keeps a halt when `results != nil`, so it falls through
    to `return nil, err`.
- **What happens:**

  ```go
  components.NewInputResolvable[M, string]("Name").Live().
      AfterStateUpdated(func(s string, ctx *ctxForm.Field[M]) (string, error) { return s, ctx.Halt("Lookup failed") })
  ```

  The live request answers 500 with body "Something went wrong" and the log shows
  `form live resolve failed: Lookup failed`. The "Action failed" toast that `halt()` sends is followed by the generic
  request-error toast, and the form isn't re-rendered.
- **Expected:** as the `halt.go` doc says, the form is re-rendered (200, or 422 as action halts now do), with the
  halt toast only.
- **Fix:** in `runLiveLifecycleBatch`, on a `*HaltError` (from the hook at `:1479` or from `checkHalt` at `:1497`),
  sync display values and return `flm.resolveForm()` with the error, as `actionFailure` (`halt.go:11`) does for
  actions. The live resolver's existing `results != nil` branch then re-renders. Add the same test shape as
  `core/form/action_halt_response_test.go`.

### D9. Custom fields render none of the field chrome: no validation messages, label, description, required mark or `Live()` wiring (docs #4)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/field/components/custom_concrete.go:25-30`: `Component()` returns only the user's component.
  - There is no field wrapper, and `custom_resolvers.go` resolves no live attributes.
  - Yet `CustomResolvable` exposes `Label`, `Description`, `Tooltip`, `Required`, `Rules`, `Live`, `DebounceMs` and
    `Broadcast`.
- **What happens:**
  - A custom field with `.Label("Colour").Required()` posting an empty value gives a 422, but the response has no
    message, so the user can't tell why the save failed. A required input in the same form shows "required".
  - The label isn't on the page.
  - With `.Live()`, the custom `<input>` gets no `data-iridium-live-field`, `hx-post` or `hx-trigger`. An input's
    `.Live()` gets all three.
- **Expected:** either the field wrapper (label, description, errors) around the component, or helpers the component
  can call to render errors and live attributes; and builder methods that do nothing should not exist.
- **Fix:** **INPUT**: decide whether custom means "bare".
  - If not bare: render the shared field wrapper around `TemplComponent` (with an opt-out such as `Bare()`), and pass
    the live attributes to the component through the `ctxForm.Field` (e.g. `ctx.LiveAttributes()`).
  - If bare: drop the no-op setters and say so in the builder's doc comment.

### D10. `NoImplicitRules` depends on call order (docs #6)
- **Severity:** medium
- **Status:** Confirmed
- **Where:** `core/field/components/input_resolvable.go`. These `AddRule` into the explicit rule list when called:
  - `Email` `:63` (`:66`)
  - `Number` `:98` (`:101`)
  - `Integer` `:107` (`:111`)
  - `NullableInteger` `:118` (`:122`)
  - `Float` `:128` (`:131`)
  - `NullableFloat` `:138` (`:141`)
  - `Pattern`/`PatternFn` `:208`/`:224` → `setPatternRule` `:252-253`

  `NoImplicitRules` (`:741`) only clears a flag that `InputConcrete.GenerateImplicitRules` (`input_concrete.go:220`)
  reads.
- **What happens:**
  - `.Email().NoImplicitRules()` + "notanemail" → 422 "Please enter valid email addresses".
  - `.NoImplicitRules().Email()` → 200.
  - `.Pattern("^[0-9]+$").NoImplicitRules()` + "abc" → 422.
- **Expected:** the order doesn't matter.
- **Fix:** derive these rules in `GenerateImplicitRules` from resolved state (input type email, integer/float flags,
  the pattern), instead of adding them at call time. The doc comment at `:740` then holds.

### D11. `Number()` on an int field keeps step 0.01, so the browser allows 1.5 and the server refuses it (docs #7)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/field/components/input_resolvable.go:98-104`: `Number()` converts to `int` but doesn't set a step.
  - `Integer()` (`:109`) and `NullableInteger()` (`:120`) do set step 1.
  - The default comes from `constants.TextNumericStep = 0.01` (`core/blocks/bfield/constants/text.go:7`).
  - The server rules `StepFrom(0, 0.01)`/`Decimals(2)` (`input_concrete.go:231-242`) pass 1.5; the int conversion then
    fails.
- **What happens:** the page renders `step=0.01`, and submitting `1.5` gives 422 "Please enter a valid value".
- **Expected:** step 1, so the browser stops it, or a clear "must be a whole number" message.
- **Fix:** in `Number()`, when the value type is an integer kind, set `NumericStepFlt = 1` and add `rules.Integer()`,
  as `Integer()` does. Fix the `Number()` doc comment (`:97`) to say it converts to int.

### D12. Layout `Attributes`/`AttributesFn` are dropped on Grid, Card, FieldSet and WizardStep (docs #9)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `view/core/field/layout/grid.templ:17-20`, `card.templ:32-38`, `fieldset.templ:17` and `wizard_step.templ:19-25`
    never spread `AttributesMap`.
  - Setters: `grid_resolvable.go:111,117`, `card_resolvable.go:245,251`, `fieldset_resolvable.go:135,141` and
    `wizard/wizard_step_resolvable.go:169,175`.
  - FM102 (`c8740c427`) only fixed the setter's type, and its test checks the resolved map, not the HTML.
- **What happens:** `.Attributes(templ.Attributes{"data-x": "1"})` is missing from the rendered page for grid, card,
  fieldset and wizard step. It is present for the tab container, repeater, wizard and tab (on the tab's button, not
  its panel).
- **Expected:** the attributes appear on the layout's root element.
- **Fix:**
  - Spread `csp.WithHTMXNonce(ctx, x.AttributesMap)` on the root element in each template.
  - WizardStep has no element of its own: use the step's section in `wizard.templ:71`.
  - Add a test that checks the rendered HTML.
  - Fix the doc comments, which say "your layout's <div/>" and end with a stray `'`: `grid_resolvable.go:110`,
    `card_resolvable.go:244`, `fieldset_resolvable.go:134`, `tabs/tab_resolvable.go:194` and
    `wizard/wizard_step_resolvable.go:168`.

### D13. Repeater `Collapsible()` renders no toggle (docs #1)
- **Severity:** medium
- **Status:** Confirmed, in a browser and by HTML diff.
- **Where:**
  - The doc comment at `core/field/layout/repeater/repeater_resolvable.go:155-157` promises "a chevron toggle on each
    card".
  - `CollapsibleBool` is resolved (`repeater_concrete.go:15`, `repeater_card_concrete.go:15`,
    `repeater_resolvable.go:342`) but no view or JS reads it: `view/core/field/layout/repeater.templ`,
    `repeater_card.templ` and `static/js/components/layouts/repeater.js`.
- **What happens:** the markup is byte-identical with and without `Collapsible()` (after normalising row ids).
- **Expected:** a toggle in each card's toolbar that folds the card's content.
- **Fix:** in `repeater_card.templ`, when collapsible, render a toolbar button with `aria-expanded` and fold the card's
  content (an Alpine `open` flag with `x-show`). The collapsible card layout is a model. Or remove the API.

### D14. `DefaultTab` matches the sanitised tab id, not the tab's name (docs #12)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/field/layout/tabs/tab_container_concrete.go:63` (`GetDefaultTabKey`) and `:81` (`hasTab`) compare
    `tab.GetID()`.
  - `GetID()` is `fieldUtil.SanitizeNameToID(name)` (`core/field/base_field_resolvable.go:56`), which turns spaces and
    dots into `_`.
  - The warning comes from `:74`.
- **What happens:** with tabs "Profile" and "My Tab", `DefaultTab("My Tab")` logs `default tab "My Tab" does not match
  any tab` and opens "Profile". `DefaultTab("My_Tab")` works.
- **Expected:** the name the tab was declared with works.
- **Fix:** compare against `SanitizeNameToID(DefaultTabStr)` (or the tab's name) in both places. Add doc comments to
  `DefaultTab`/`DefaultTabFn` (`tab_container_resolvable.go:46,51`).

### D15. Shortcuts compare `event.key`, so Alt/Option (and Shift+digit) shortcuts never fire on macOS (docs #13)
- **Severity:** medium
- **Status:** Present in code (JS, not run in a browser)
- **Where:** `static/js/utils/shortcut.js:42` matches `event.key.toLowerCase() === config.key.toLowerCase()`. Nothing
  in `static/js` uses `event.code`. `core/attributes/shortcuts` accepts `alt`/`option`/`opt`.
- **What happens:** on macOS, Option+1 gives `event.key === "¡"` and Option+S gives `"ß"`, so `Shortcut("alt+1")` on a
  tab (`core/field/layout/tabs/tab_resolvable.go:87`) never matches, although the hint shows ⌥1. Shift+1 gives `"!"`
  everywhere.
- **Expected:** the shortcut fires on every platform.
- **Fix:**
  - When the shortcut has Alt (or Shift with a digit or punctuation), match `event.code` (`Digit1`, `KeyS`); fall
    back to `event.key` otherwise.
  - Add JS tests with `{altKey: true, key: '¡', code: 'Digit1'}`.
  - Rebuild `static/assets`.

### D16. Header actions get no table state (tables T1)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/action/actions/action_resolvers.go:160-171`: `registerTableHeaderAction` builds the context from
    `request.NewTableRequest(r)`, never sets `TableFEID`, and registers with a nil attribute strategy (`:170`). So the
    button gets a plain `hx-post` (`core/attributes/action.go:9-27`).
  - Row actions use `TableRowActionAttributes` (`:29-36`), which wraps the URL in `wrapServerQueryString`.
- **What happens:** after searching (`?search=Cy`), the header action's callback sees `ctx.TableRequest.Search == ""`
  and `ctx.TableFEID == ""`.
- **Expected:** the callback sees the current search, filters, sort, page and FEID. The alias comment at
  `cmd/alias/templates/table.go:97-98` says it "will receive the current table's state".
- **Fix:** give header actions the query-string-wrapping attribute strategy and fill `TableFEID` from the post.
- **Decision (owner, 2026-10-11):** header actions on tables should receive the table's current search and filter
  state (plus sort, page and FEID). Implement the fix; don't just correct the alias comment.

### D17. `RowIndex` is always 0 in row and menu action callbacks (tables T2)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - The context factories at `core/action/actions/action_resolvers.go:196` (row) and `:231` (menu) never set
    `RowIndex`; only rendering does (`core/table/table_resolvers.go:248`).
  - It is promised at `core/context/ctxTable/table_row_action.go:15-16` and `core/table/table_definition.go:495,684`.
- **What happens:** posting the third row's action gives `RowIndex=0` with `Model.ID=3`, for both row and grouped menu
  actions.
- **Fix:** post the index (`hx-vals`/query), parse it as untrusted and clamp it; or document `RowIndex` as render-only
  (for `Can`, `Hidden` and labels).

### D18. Menu (grouped/context) action items ignore style, size and link (tables T4)
- **Severity:** medium
- **Status:** Confirmed
- **Where:** `view/core/field/layout/menu_action.templ:46` hard-codes `<button class="ir-menu-item">`. `IViewMenuButton`
  (`:9-20`) exposes no style. `IsHTMLLink()` is on the interface but a `<button>` is always rendered.
- **What happens:** `.Destructive()` and a plain menu action render the same `class="ir-menu-item"`. The setters on
  `MenuActionResolvable` (`menu_action_resolvable.go:156,180,210`) have no effect.
- **Fix:** expose the style on the interface, render a variant (a data attribute or a destructive menu-item class
  with CSS next to `.ir-menu-item`, `static/iridium.css:3306`), and render an `<a>` for links. Or remove the setters.

### D19. A filter's `DefaultValueArr` applies only its first value (filters F1)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/table/table_resolvers.go:641-658` (`filterDefaultValue` → `GetSingleDefaultValue`,
    `core/table/filter/filter_field.go:53-57`).
  - `applyFilterDefaults` (`:665-687`) injects `Values: []string{def}`.
  - `core/table/table_instance.go:254-262` (`DefaultFilters()` is a `map[string]string` sent to the client).
  - `disabledFilterValues` (`core/table/table_state.go:112-129`) does use every value.
- **What happens:** a `Multiple()` select filter with `DefaultValueArr([]string{"a", "b"})` shows only the "a" rows,
  and `defaultFilters` is `{Status: "a"}`.
- **Fix:** resolve defaults as `[]string`, inject them with `Multiple` set, and type `DefaultFilters` as
  `map[string]any`, giving a list for a multiple filter. Share the helper with `disabledFilterValues`.

### D20. The time filter's picker never shows the applied value from the URL or a default (filters F2)
- **Severity:** medium
- **Status:** **Fixed** by `1ae47d81e` "Show a time filter's current value in its picker" (checked 2026-10-11:
  `data-picker-default="2026-01-15"`; a range splits into two dates, but only on the English " to ", see D21).
- **Where:**
  - `core/table/filter/filter_field_resolvable.go:54` builds the field with an empty `ValueArr`.
  - `time_filter_resolvable.go:124-130` and `time_filter_concrete.go:138-149` never fill it.
  - `view/blocks/fields/time.templ:45,53` render `data-picker-default` from it.
  - `static/js/components/date_picker.js:173-188` handles clears only. There is no hydration like the select filter's
    (`select.js:161`).
- **What happens:** `?filter[CreatedAt]=2026-01-15` (or a `DefaultValue`) filters the rows and shows the chip, but
  the picker renders `data-picker-default="\"\""`.
- **Fix:** set the concrete filter's `ValueArr` from `ctx.TableRequest` (or the injected default) when resolving any
  filter. For range mode, split the value (see D21); or have the picker `setDate` from the table state.

### D21. The time filter's range value uses flatpickr's translated separator (filters F3)
- **Severity:** medium
- **Status:** Present in code
- **Where:**
  - `static/js/utils/i18n.js:35-45,142` loads the flatpickr locale.
  - `static/js/components/date_picker.js:113` uses it, and `:378` broadcasts `inputEl.value`, which flatpickr joins
    with `l10n.rangeSeparator`: " to " in English, " bis " in German, " au " in French.
  - The server passes the raw string through (`core/table/table_resolvers.go:439-448`), so every `WithFilter` parses it
    itself, and a `strings.Cut(v, " to ")` breaks for other languages.
- **Fix:** in range mode, send the two dates as a two-value list (as multiple mode does) or with a fixed separator,
  and add a helper such as `driver.Filter.Range() (from, to string, ok bool)`.

### D22. A filter naming no model field, or a time filter without `WithFilter`, replaces the table with a generic error (filters F9)
- **Severity:** medium (developer experience)
- **Status:** Confirmed
- **Where:**
  - The driver errors are clear (`core/driver/slicedriver/driver.go:733,736`, `core/driver/gormdriver/driver.go:171`:
    "register a custom filter with WithFilter").
  - But `core/table/table_resolvable.go:88-93` then hands a nil payload to the view (`table_instance.go:325-327`).
- **What happens:**
  - The table loads until a value is applied (`?filter[Nope]=x`).
  - Then, even in development, the table becomes "We encountered an error rendering this component."
    (`view/utils/rendering_error.templ:6`).
  - The useful message is only in the log, followed by a misleading "can not resolve named view … with a nil payload"
    stack trace.
- **Fix:**
  - Check when the table is built: every filter key must be a driver-comparable field or have `WithFilter`; time
    filters always need one.
  - In development, show the driver's message in the placeholder.
  - Stop after the first error.

### D23. `Set[T]` ignores the target field's type, so unparseable state goes into the draft (docs #20)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - The generated alias `cmd/alias/templates/form.go:141-143` does `ctx.SetArr(path, types.ToStringArr[T](values))`.
  - `core/form/lifecycle.go:1672-1724` (`setArrFn`) stores it (`SetPresent`, `:1701`) without the target's codec.
  - `Get` has `ParseTargetFn` (`core/context/ctxForm/field.go:111-127`), but `Set` has no counterpart.
- **What happens:** a live hook calls `Set(ctx, "Age", "abc")` on an `Integer()` input. It returns nil, and the input
  re-renders as `type="number" value="abc"`, which the browser shows blank. An error comes back only if `Age` has a
  typed `AfterStateUpdated`: `strconv.Atoi: parsing "abc"`.
- **Expected:** `Set` serialises through the target's codec and returns an error when the value doesn't fit the
  target's type.
- **Fix:** add a `SerializeTargetFn` on the field context that uses the target's `SerializeState`, and use it from
  the alias `Set[T]` and `SetArr`.
- **Related (docs only):** a `Set` chain runs the target's `AfterStateUpdated` without running its rules. A target
  with `GreaterThanOrEqual(0)` got `-5` in its hook. That looks intended: `input_resolvable.go:635-637` mentions the
  hook, not validation. Say so in the doc comment.

### D24. Indexed `[]bool` fields drop trailing falses (docs #25)
- **Severity:** medium
- **Status:** Confirmed
- **Where:**
  - `core/form/lifecycle.go:1322-1380` (`AutoBindArrays`): absent entries are skipped (`:1353-1357`), and the slice is
    sized by the highest index that has a value (`:1370`), not the highest declared index.
  - On create forms, `initialValuesToState` (`core/form/form_state_transport.go:55-77`, `isInitialModelZero` `:73`)
    drops `false`/`0`, so a posted `false` equal to that baseline isn't recorded.
- **What happens:** three switches `EnabledServices[0..2]` on a `[]bool` field (also with `.Checkbox()`):

  | Submitted | Model |
  |---|---|
  | only `[0]` on | `[true]` |
  | `[0]=true`, `[1]=false`, `[2]=false`, all touched | `[true]` |
  | only `[1]` on | `[false true]` |
  | only `[2]` on | `[false false true]` (correct) |
- **Expected:** one element per declared control: `[true false false]`.
- **Fix:** size each group to the highest declared index in `allowedFields` plus 1, filling missing positions from
  the field's state or zero (`"false"` for switches).

### D38. Explicit date rules on a date-only field compare against midnight UTC (found after the alpha.6 upgrade)
- **Severity:** medium
- **Status:** Confirmed at `1ae47d81e` (docs agent, httptest harness)
- **Where:** the date rules in `core/rules/dates.go` (`DateAfter`, `DateAfterOrEqual`, `DateBefore`,
  `DateBeforeOrEqual`, `DateEquals`) vs the calendar-date bound logic `MinDate`/`MaxDate` use since `bb3e0416f`
  (`core/field/components/time_concrete.go`, `dateBound`).
- **What happens:** a date-only `FormTime` posts midnight UTC of the picked day. `MinDate(time.Now())` accepts today,
  but `.DateAfterOrEqual(time.Now())` on the same field refuses it. Bounds written in local time misfire outside UTC
  (e.g. in America/Toronto a `DateAfterOrEqual` of local Jan 1 refuses Jan 1).
- **Expected:** on a date-only field, explicit date rules compare calendar dates, the same as `MinDate`/`MaxDate`.
- **Fix:** have the date rules (or the field when it attaches them) normalise both sides with the same date-only logic
  as `dateBound` when the field has no time. The docs currently tell readers to give date-picker rules midnight-UTC
  bounds or to use `MinDate`/`MaxDate`.

## Found in the panels, pages, drivers and actions pass (alpha.6 = `1ae47d81e`, not yet re-verified separately)

Line references are at `v0.1.0-alpha.6`. Each was reproduced or read by the docs agent named; fold them into the
severity sections when you triage.

### P1. A panel at the site root redirects every route to itself (medium)
- **Where:** `core/panel/panel_resolvable.go:458-459` mounts `a.path+"/{path...}"`, which becomes `//{path...}` when
  the path is `""` or `"/"`.
- **Repro:** `panel.NewPanel(mux).Path("").PanelItems(dashboard, resource).PanelMiddleware(middleware.Spa).RegisterRoutes()`,
  then GET `/customers/list`: 307 to the same URL, looping. Only `/` is served.
- **Expected:** a panel at the root works, or `Path("")` panics with a clear message. **INPUT:** should root panels
  be supported?

### P2. `BaseResource.Driver`/`DriverFn` are never read (medium; DECIDED 2026-10-12: remove them)
- **Where:** `core/resource/resource.go:74-91`. The comment claims the driver is used for table listing, form
  load/save and navigation badge counts; nothing calls `GetDriver()`. `GetTable`/`GetForm` are never set either.
- **Decision (owner):** remove `Driver`/`DriverFn` (and the dead `GetDriver`/`GetTable`/`GetForm` plumbing) from
  resources. Update everything that calls them in the same change: the `cmd/iridium` `make:resource` template
  (`resourceTemplate` calls `.Driver(d)`), the `cmd/alias` templates, AGENTS.md and `docs/`. The docs site has already
  stopped calling `Resource(...).Driver(...)`.

### P3. Default sidebar order is effectively random (low; DECIDED 2026-10-12: default to registration order)
- **Where:** `core/page/panel/IPanel/interface.go:126` (nav) and `:237` (page tabs) default the order to
  `hashNameToOrder(name)`, a stable FNV hash in 1000–1999. `navLinkGroupLess` (`core/layout/navigation/nav_link_group.go:197`)
  breaks ties by lower-cased name, then key. Groups keep insertion order unless `NavGroupOrder` is set. So the
  default is stable but arbitrary: not registration order, and not alphabetical. The `PanelItems` comment and
  `core/resource/resource.go:150` both claim insertion order.
- **Decision (owner):** default the sidebar (and page tabs) to registration order. `NavigationOrder`/`PageTabOrder`
  still override it. Keep orders stable across renders: e.g. assign each item its registration index as the default
  order, and keep explicit orders in 0–999 sorting before or after as today.

### P4. Panel branding reads `config.Config` when `NewPanel` runs (low)
- **Where:** `core/layout/navigation/nav_top_menu.go:21` copies AppName/AppDescription/AppIcon at construction. A
  panel built before `NewIridiumApp(cfg)` shows "Iridium / v0.1.0". Same class of bug as D-items about
  `InputDebounceMs`. Read the config lazily.

### P5. `NavSideFullyCollapsible` does nothing (low; INPUT: implement or remove)
- **Where:** `static/js/components/sidebar.js:9-15` treats anything but "top" as left.

### P6. The sidebar switcher persists a style the user never chose (low)
- **Where:** `sidebar.js:231` `savePersisted` runs on every swap. Returning users keep the old layout after the app
  changes `NavStyle`, unless the switcher is hidden. Persist only on an explicit toggle.

### P7. `NoAvatar()` still renders the initials circle (low)
- **Where:** comment says "not even the default placeholder"; `view/core/field/layout/menu.templ`
  `UserMenuComponent` still renders it.

### P8. Small API inconsistencies (low)
- `CustomPanelPage.Slug()` returns nothing, so it can't be chained (`core/page/panel/custom_panel_page.go:102`),
  unlike `PanelNavGroup.Slug`.
- `NavTopLink` uses its URL verbatim, while `PanelNavLink` and `HXRedirect` are panel-relative.
- `Panel.SSE(mw...)` only sets stream middleware (SSE is always mounted at `<path>/ir/sse`;
  `panel_resolvable.go:559`). Rename it, or fix the comment.

### P9. Page `HeaderActions` accept any action kind and type-assert at render (medium)
- **Where:** `PanelTablePage.HeaderActions` / `PanelFormPage.HeaderActions` take any `actions.IActionResolvable[T]`,
  so a table `HeaderAction` or a `RowAction` compiles there. `ActionResolvable.Resolve` then does an unchecked
  `ctx.(ButtonContext)` (`core/action/actions/action_resolvable.go`, called from `core/page/panel/resolvers.go:237`),
  which would panic at render. Read only, not reproduced. Narrow the parameter type, or check the assertion with a
  clear error.

### P10. `ctx.Reload()` without `HX-Current-Url` redirects to the action's own POST URL (low)
- **Where:** `core/context/context.go:153`. htmx always sends the header, so this is rare (e.g. non-htmx clients).

### P11. Toasts cover page-header actions (low, UI)
- The default top-right toast position sits on top of the page-header action buttons. A persistent error toast
  blocks them until it's dismissed.

### P12. Leftover TODO on `panel.NewHeaderAction` (low)
- `core/panel/constants.go:21` says "TODO - double check that resolver!". It works in the docs example; resolve
  or remove the TODO.

### P13. GORM driver: any `Joins` in `WithGlobalQuery` breaks `Query` (medium)
- **Where:** the ID tie-breaker at `core/driver/gormdriver/driver.go:784-789` orders by an unqualified `id`.
- **Repro:** `Get[Order]().WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Joins("Customer") }).Query(ctx,
  driver.Query{Limit: 10})` fails with `ambiguous column name: id` (SQLite).
- **Fix:** order by `clause.Column{Table: clause.CurrentTable, Name: idColumn}`.

### P14. The default file uploader keeps the storage paths that were set when the field was built (medium)
- **Where:** `core/field/components/file_upload_resolvable.go:43` reads `config.Config` at construction. A field built
  before `NewIridiumApp(cfg)` (the normal `main.go` order) keeps `./storage/tmp`/`./storage/files` and ignores the
  configured paths. Reproduced. Same class as P4 and the `InputDebounceMs` item: read the config lazily, per request.

### P15. `FileUpload` `Path`/`PathFn` values aren't cleaned before `filepath.Join` (WON'T FIX: owner decision 2026-10-12, apps own their paths; the docs keep a short warning)
- A `PathFn` built from user input (e.g. a record field) can escape the storage folder with `..`. Clean the path and
  refuse anything outside the root. The docs now warn about it.

### P16. Slice driver: the next ID is computed once (low)
- **Where:** `core/driver/slicedriver/driver.go:84-108` (used at :427, :516). A record appended to the slice outside the
  driver makes the next `Create` reuse an existing ID. Recompute the ID, or check for collisions, under the lock.

### P17. `NewPtrSliceDriver` stores the caller's pointer on Create/Update/Upsert (low)
- Changing the model afterwards mutates the store without the lock. Documented; consider copying.

### P18. `RegisterExternalPages` never serves its pages (high)
- **Where:** `core/iridium/app.go:113` stores them, but `InitRoutes` (`core/iridium/iridium.go:62`) never registers
  them. Upstream commit `2d1373663` removed the registration loop.
- **Repro:** `app.RegisterExternalPages(FormPage("/feedback", f))` then `Initialize(mux)`: GET `/feedback` → 404.
  Calling `p.RegisterRoutes(wrapper.NewGeneralMux(mux))` yourself works (the docs show this workaround).
- **Fix:** restore the loop in `InitRoutes`, with a regression test.

### P19. Standalone pages get no notifications or `#content` unless their View sets them up (medium)
- **Where:** the standalone root (`view/root/root.templ`) has no `#content`, and the SSE stream is only set up in
  `app_content.templ`. `example.UserLoginPage` works because its own `login.templ` adds `x-data="global_sse"` with
  `data-sse-route` (failed-login toasts do show; confirmed by the owner). A plain standalone `FormPage` without such
  a View gets no toasts, and `ctx.Reload`/`HXRedirect` plus the form's default reload-after-submit
  (`core/form/form_resolvers.go:939`) fail with "htmx Target not found".
- **Repro:** a standalone contact `FormPage` whose action sends a notification and doesn't redirect.
- **Fix:** give the default standalone root the same SSE and content plumbing the login template adds by hand, or
  fall back to a full redirect when there's no `#content` (**INPUT**). At minimum, document the `global_sse`
  wrapper for custom standalone views.

### P20. Standalone pages get wrapped in the panel by `middleware.Spa` (medium)
- With `Spa` in `PanelMiddleware` (as recommended), a standalone page renders the panel shell around a second `<html>`
  document unless it calls `SkipPanel()`. `StandalonePages` is documented as rendering without chrome. Skip standalone
  pages in `Spa`, or make `StandalonePages` imply `SkipPanel`.

### P21. `RecordAction` on a record page doesn't inherit the page's driver (medium)
- Without one, clicking it gives a 500 ("record action requires a driver… call .Driver(...)"), and the action has no
  `.Driver` method, only `DriverFn`. Inherit the page form's driver, or add `Driver(...)`.

### P22. `Breadcrumbs()`/`BreadcrumbsFn` do nothing visible (low)
- `view/root/page/panel_page.templ` never renders breadcrumbs. Implement them or remove the methods (the docs leave them out).

### P23. Standalone `TablePage.GetComponent` returns a bare fragment (low)
- `core/page/panel/table_page.go:33` returns the table fragment with no HTML document and no `View` hook, unlike `FormPage`.

### P24. Small UI issues on resource pages (low)
- A disabled `FormSelect` on the view page isn't styled as disabled (it does have `aria-disabled="true"`).
- On record pages (view/edit), the resource's sidebar group renders collapsed.

## Found in the final docs pass (2026-10-12, alpha.6 = `1ae47d81e`, not yet re-verified separately)

Found by the docs agents named in brackets, with a repro or by reading the code. Fold them into the severity sections when
you triage. **INPUT** = needs an owner decision.

### Actions, notifications
- **Q1. Calling `Callback` twice on one action panics at startup (medium)** [repeater/tutorials].
  `core/action/actions/action_resolvable.go:92-99`: each call adds another route registration, and the panic says the
  route "conflicts with" itself. Repro: `RowAction("x").Callback(f).Callback(g)` in a table on a panel, then
  `Initialize`. This also breaks "build a base action, override its callback" patterns. Replace the callback instead.
- **Q2. `Send(ctx)` after the handler returns renders an error toast (medium)** [notifications].
  `core/notification/notify.go:50-57` renders with `ctx.GetRequest().Context()`, which is cancelled once the request
  ends ("notification render failed: context canceled"), so the user gets "Something went wrong". Repro: in an action
  callback, `go func(){ time.Sleep(3*time.Second); notification.New("x").Send(ctx) }()`. Fix: render with
  `context.WithoutCancel(...)`. Anonymous sessions currently have no supported way to receive a toast from background work.
- **Q3. `ctx.HardReload()` from an action redirects to the action's own URL (medium)** [widgets, customization].
  `core/context/context.go:~181-184` uses `Request.URL.RequestURI()`, e.g.
  `HX-Redirect: /panel/header-actions/<slug>`, and a GET there gives 405. Use `HX-Current-Url` as `Reload` does (same
  family as P10).
- **Q4. Toast timing and options (low)** [notifications].
  - `TimeoutMs(0)` silently becomes 5000 (`static/js/components/sse.js:221`, `payload.timeoutMs || 5000`), while
    the client `notify` event treats `timeout: 0` as "close now". The server field is `timeoutMs`; the event's is `timeout`.
  - The "connection lost"/"failed" toasts still show an X: `sse.js:282` `notifyUser` drops `dismissable`.
  - `MustBeDismissed()` + `NotDismissable()` makes a toast nobody can close until a reload. Guard it or warn.
  - One position for the whole stack: a toast with a new position moves every toast on screen (`notifications.js`
    `showToast` sets `this.position`). It may be intended.

### Widgets
- **Q5. Stats don't update after `ctx.Reload()` (medium).** The reload changes `data-count-to`, but the counter's init
  doesn't run again (`view/core/widgets/stat_widget.templ:22`, `static/js/components/stat_count.js:9`). Repro: a stat with
  `DescriptionFn`, plus a table-widget row action that changes the data and calls `ctx.Reload()`.
- **Q6. Charts are single-colour (medium).** `static/js/components/apex_chart_options.js` hardcodes
  `colors: [chartColour]`. Multi-series charts can't be told apart. Pie/donut get no labels or colours and render tiny,
  and heatmap is grey. The area gradient fill is also applied to `line` charts, so the line is faint.
- **Q7. ChartData gaps (low).** `ChartWidgetConcrete.Options`/`SetOptions` exist but nothing sets or uses them
  (`core/widget/chart/chart_widget_concrete.go`). `height` is only read when it's an `int` (`view/core/widgets/chart.templ`).
- **Q8. Chart/stats slugs get no leading `/` (low)**, unlike table and form widgets. They're glued onto the page route
  (`/widgets-chartssales`, DOM id `chart-/widgets-chartssales`), which breaks custom widgets with routes. Also a typo in
  the `StatWidget` alias comment ("staticitics", `cmd/alias/templates/widgets.go`).

### Customization, i18n, logging
- **Q9. `Spa` renders the page shell before later middleware runs (medium; INPUT)** [customization].
  With `PanelMiddleware(middleware.Spa, middleware.Lang)` the page stays `lang="en"` and the navigation stays
  untranslated (`network/middleware/spa.go:55+`). `Lang` has to come before `Spa`. And since the user is only known
  in `AuthMiddleware` (after `PanelMiddleware`), a user's `GetLocale()` can never apply to the shell.
- **Q10. Field concretes render `name=""` (medium).** `NewInputConcrete("email")` (and the select/switch ones) only set
  `NameStr`, but `GetName()` returns `DataPathStr` (`core/field/components/input_concrete.go`,
  `core/field/base_field_concrete.go:121`), so standalone fields post nothing. `blocks.NewButton(name)` uses its argument
  as the label and renders `name=""`. Default `DataPathStr`/`TreePathStr` to the name.
- **Q11. Asserts can panic in production during setup (medium).** `config.Config`'s package default has
  `EnableInternalAsserts: true` (`config/config.go:497`) until `NewIridiumApp` runs, so an assert hit during setup
  before that (e.g. `asset.Theme("default")`) panics even in production.
- **Q12. Logging (low).** A logger installed with `SetLogger` gets every level, because filtering lives inside `StdLogger`
  (`core/logger/logging.go`). `LevelFromString` treats an unknown string ("warning") as debug.
- **Q13. `SetTranslator`'s fallback locale is overwritten at `Initialize` (low)**: `core/iridium/app.go:123`
  `i18n.SetDefaultLocale` forces both the locale and the fallback to `AppLocale`.
- **Q14. No OS dark-mode detection (low; INPUT).** `static/js/utils/dark_mode.js` defaults to light and never checks
  `prefers-color-scheme`. `root.templ` hard-codes `class="dark"` until the JS runs.
- **Q15. iridium-icons v1.0.9 API (low).** `Size(string)` but `GlobalSize(icon.Size)`. `Attributes` replaces the map
  while `GlobalAttributes` merges. `Definition`'s comment says unused icons are omitted, but `icons_gen.go` declares
  every icon as a `var`, so all ~1,700 are linked. `Global*` mutate shared pointers without locking.
- **Q16. Header action routes use the label as the slug, including non-ASCII (low)**, e.g. `/header-actions/日本語`.

### Auth
- **Q17. The example login page wipes the password field (medium).** `core/page/example/login.go:39` makes `Email`
  `.Live()`, and the live re-render resets the password input. Repro: type a password, edit the email, wait ~1s: the
  password is `""`. Typing the email and submitting within the debounce can also give 400 ("can no longer be
  continued"). **INPUT:** drop `Live()`, or have morph keep password inputs?
- **Q18. `checkCredentials` nil handling (medium)** (`core/context/cookie.go`). It calls `user.UserFactory()` without a nil
  check, so signing in with no registered user type panics (its "user factory not configured" branch is unreachable). A
  `GetByIdentifier` returning a typed-nil `*User` with a nil error passes `u == nil` and is dereferenced
  (`SessionUser` handles this; this function doesn't).
- **Q19. Gates and policies (low).**
  - `bootstrap/auth/gate/gates.go:176`: `After(ctx, ability, result)` is only called when the method is missing, and
    always with `result=false`.
  - Gate callbacks aren't panic-recovered, while policy methods are.
  - `policies.go:111`: the "expected N parameters but got M" message prints the method's count as "expected".
  - Policy dispatch silently denies pointer-receiver methods when a value is registered, and kebab-case abilities
    (`"view-any"`). The development warning promised at `policies.go:44` isn't implemented.
- **Q20. `login.templ` links (low).** "Reset your password" is hard-coded to `/admin/reset-password` (no such page), and
  the unused `Form()` template links to `<panel>/register`.

### Advanced (views, attributes)
- **Q21. `ContentTop`/`ContentBottom` hooks vanish after SPA navigation (medium).** They render inside `#content`
  (`view/root/app/app_content.templ:49-53`); nav links swap `#content` innerHTML
  (`view/core/navigation/nav_link.templ:119-120`), and `middleware.Spa` answers those requests with page content only
  (`network/middleware/spa.go`, `navigatesContent`). Repro: a `ContentTop` hook on a panel with two pages; navigate
  from one to the other.
- **Q22. Static attributes in templates make user attributes silently ignored (medium; generalises T11).** E.g.
  `class` on inputs (`view/blocks/fields/text_input.templ:93` vs the spread at `:102`), on buttons
  (`view/blocks/button.templ`), and `x-data` on the table root (`view/core/table/table.templ:140-144`). They render as
  `class="ir-input" class="my-input"`, and the browser keeps the first. **INPUT:** merge `class`, or add `ExtraClass`?
- **Q23. Attribute precedence is inconsistent (low).** Field attributes override Iridium's (`core/field/attributes/live.go`,
  `maps.Copy`), while action attributes are overridden by Iridium's (`core/action/actions/action_resolvers.go:450-453`).
- **Q24. Dead or unregistered view consts (low).**
  - `views.ActionView` is registered but never resolved (actions render via `views.Button`).
  - Registered but never rendered: `NavSideBarFooter`, `NavTopBarFooter`, `DatabaseNotificationTrigger`, `PagePanelForm`.
  - `LayoutMenu` is resolved (uncalled) but never registered.
  - Unused: `PagePanelBase`, `PagePanelTable`, `Dashboard`, `FormViewExternal`, `TableHeaderAction`/`TableRowAction`/
    `TableBulkAction`, all `Table*Filter` consts except tabs, and `TextFieldSet`.
  - Duplicate resolver names: `FormPageResolver`==`FormPanelPageResolver`, `FormResolverLive`==`FormLifecycleResolverLive`,
    `FormResolverAction`==`FormLifecycleResolverAction`.
- **Q25. Override registration order is a trap (low; INPUT).** An override registered in an `init` of a package that
  doesn't import `core/iridium` is replaced by the defaults. A resolver override registered before the type's first
  construction is replaced by Iridium's lazy registration (e.g. `core/field/components/input_resolvable.go:31`). There's
  no API to look up or wrap the current view/resolver.

### Repo housekeeping
- **Q26. README (low):** the badge links iridiumgo.dev (not goiridium.dev), the mailto has a typo (`gpiridium.dev`), and
  the Discord link (`discord.gg/838688888`) differs from the docs' (`discord.gg/WpCQ3EVRwg`).

### Wizard layout (found 2026-10-12 while documenting it; alpha.6)
- **Q27. The form's own footer isn't hidden under a wizard, so there are two Submit buttons (medium).**
  `static/iridium.css:1145` targets `.ir-form:has([data-form-hide-footer-when-wizard]) > footer`, but the form
  renders `<div data-form-footer>` (`view/core/form/form.templ:113-115`). Fix: `> [data-form-footer]`. The docs
  work around it with `Form().HideFooter()`.
- **Q28. Enter submits the whole form from any wizard step (medium).** The comment at
  `view/core/field/layout/wizard.templ:14-16` says Submit only on the last step prevents this, but the hidden wizard
  Submit button is still the form's default button (Enter in step 1 posts `/form/action`).
- **Q29. Wizard step markers (low).**
  - Non-skippable markers can't be clicked, even for visited steps. `wizard.js:5-9,85-92` (`go()` gated on `furthest`)
    intends that, but `wizard.templ:139-148` only binds `@click` when the wizard is Skippable.
  - Skippable markers have `role="button" tabindex="0"` (`wizard.templ:131-137`) but no Enter/Space handler.
  - Disabled steps have no disabled marker style and can still be visited.
- **Q30. The wizard's Submit (low).**
  - Its label falls back to the i18n "ui.actions.submit", not the form's `SubmitLabel` as `wizard_resolvable.go:44-46,101-102` say.
  - It renders unconditionally (`wizard.templ:110-118`), ignoring form `Disabled()`, a disabled wizard and view-operation forms (read, not tested).
- **Q31. Wizard steps render no grid (low).** `wizard_step.templ:19-25` loops over fields, and `wizard.templ` ignores
  `SchemaColumnsArr`. So `SchemaColumns*` on the wizard/steps and `ColumnSpan` on fields in a step are silently
  ignored, and `.ir-wizard-step-content[class*="grid-cols-"]` (`iridium.css:1107-1114`) is dead. INPUT: render a grid like `FormTab`?
- **Q32. Wizard footer alignment (low).** On step 1, Next sits on the left (`justify-between` with Back `x-show`-hidden);
  the CSS comment (`iridium.css:1124-1135`) says Next/Submit should be right-aligned.
- **API gap:** no `FormWizard`/`WizardStep` aliases (commented out in `cmd/alias/templates/form.go:13,128-136`, "Coming
  after V1"). The docs ship two helper funcs; delete `FormWizard`/`WizardStep` from `iridium-specs/sandbox/layouts/wizard.go`
  when the aliases land. No per-step validation gating on Next ("v2 feature"), and no starting/default step.

### Color picker (found 2026-10-12 while documenting it; alpha.6)
- **Q33. The colour field's hex label goes stale after any morph (medium, visible).** `view/blocks/fields/color.templ:28`
  uses an inline `x-data="{ val: ... }"` with `<span x-text="val">` (`:44`). hx-alpine-compat keeps Alpine state across
  morphs, and the post-morph pass (`static/js/iridium.core.js:102-108`) only covers global_select, date_picker,
  file_upload and range. Repro: a live colour field: pick red, then green; the swatch is green but the label says
  `#ff0000`. Fix: a `global_color` component with a `syncFromDOM` reconciler, like `global_range`.
- **Q34. Colour defaults and empty values (low).**
  - `DefaultValue("#FF8800")`/`("red")` shows that exact text in the label (`color.templ:19-27`), while the browser
    normalises what it submits. Normalise or validate defaults.
  - An empty value renders and saves back as `#000000` (`color.templ:23-25`); there's no way to say "no colour".
    INPUT: `Nullable`/`Clearable`?
- **Q35. A ReadOnly colour picker stays editable (low).** `color.templ:38` renders `readonly`, which browsers ignore on
  `type=color`; the server then discards the value. Render it disabled, or block clicks.
- **Q36. Misleading rule methods on `ColorResolvable` (low)** (`core/field/components/color_resolvable.go:476-639`):
  `Alpha()` is the letters-only rule (always fails on `#…`, and is easy to read as "alpha channel"), `Uppercase()` always
  fails (browsers send lower case), and `Email`/`IPAddress`/`JSON` make no sense on a colour. Trim the generated rule set.
- **Q37. A live POST without `X-Iridium-Field` returns 500 (low)** (`core/form/form_resolvers.go:591` →
  `form_net.go:94`). A 400 fits better.

- **Q38. `CanAccess` takes a different context per page type (low; INPUT).** `TablePage.CanAccess` takes
  `*context.Context` (`core/page/panel/table_page.go:44`), `PanelFormRecordPage.CanAccess` takes
  `*ctxPanel.PanelPageRecord[T]` (`panel_form_record_page.go:81`), and the rest take `*ctxPanel.PanelPage`
  (`custom_panel_page.go:86`, `panel_table_page.go:67`, `panel_form_page.go:87`, `form_page.go:68`). Is the
  `*context.Context` on `TablePage` intended?

- **Q39. Field names that don't match a model field are dropped silently (medium).** A wrong-case name
  (`FormInput("name")` on `Name`), an unexported field, or a field with a `form:"..."` struct tag: the submit succeeds and
  the value never reaches the model. Add a development-mode warning at definition or first resolve.
- **Q40. A form-state rejection's reason is only logged at debug (low).** `core/form/form_state_transport.go:264-279`.
  At info or above, users only see "form action resolve failed". Log the `reason=` at warn. INPUT: should the
  "can no longer be continued" message itself say why (session lost, expired, key changed)?
- **Q41. The startup banner hard-codes "v0.0.1" (low)** (`core/iridium/iridium.go:207`).
- **Q42. Two fields with the same name at the same level don't trigger the "duplicate data paths" panic (low).**
  `core/form/root.go:77`; the second seems to overwrite the first.

- **Q43. Apps can't be built in parallel tests (low; INPUT).** `NewIridiumApp`/`Initialize` write package globals
  (`iridium.App` in `core/iridium/app.go:39`, `config.Config`, `auth.Store` at `app.go:123`), and building resources
  touches shared registries too. Repro: `t.Parallel()` on tests that each build an app, then `go test -race` reports a
  data race. Building apps one after another is fine (the docs say so).
- **Q44. A `Halt` can't be told apart from a validation failure (low; INPUT).** Both answer 422 with
  `X-Iridium-Validation: true`, and the Halt message only goes out as an SSE toast. A distinct header or status would let
  clients and tests tell them apart. (Related: P10, where `ctx.Reload()` without `HX-Current-Url` points at the
  POST-only action route; this also affects tests and non-htmx clients.)

## Low

### D25. The `2xl` breakpoint is accepted but has no CSS (docs #14)
- **Severity:** low
- **Status:** Confirmed
- **Where:**
  - `core/field/fieldUtil/columns.go:18` lists `"2xl"`, and `BuildGridColsClass`/`BuildColumnSpanAttrs` (`:88-133`)
    emit `2xl:` grid and span classes.
  - The safelist at `static/iridium.css:230-231` covers only `sm`, `md`, `lg` and `xl`; the built CSS has no `2xl`
    grid or span rules.
- **What happens:** `SchemaColumns({"xs": 1, "2xl": 4})` renders the class, which does nothing.
- **Fix:** add `2xl:` to both safelist lines and rebuild; or drop `2xl` from `breakpoints` and warn.

### D26. `FormTabs.Label` is never rendered (docs #10)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `core/field/layout/tabs/tab_container_resolvable.go:34` ("shown beside the tab strip").
  `view/core/field/layout/tab_container.templ` renders each tab's label (`:58`), never the container's.
- **Fix:** render a heading beside the tab strip and point the tablist's `aria-labelledby` at it; or correct the
  comment.

### D27. Tab panel ids are JSON-quoted (docs #11)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `view/core/field/layout/tab_container.templ:37-38,45` (button) and `:74-75,79` (panel). Both use
  `tabId := string(json.Marshal(tab.GetID()))` for `id` and `aria-controls`.
- **What happens:**
  - The panel's id is `tabpanel-"Profile"` (rendered as `id="tabpanel-&#34;Profile&#34;"`), so
    `querySelector('#tabpanel-"Profile"')` throws.
  - Ids aren't scoped to the container, so two containers, or repeater rows, with the same tab names duplicate them.
  - Buttons have no id, and panels no `aria-labelledby`.
- **Fix:**
  - Keep the JSON only for `data-tab-id`; `tab_button.js:8-10` and `tab_container.js:7,15-17` `JSON.parse` it.
  - Use the plain sanitised id prefixed with the container's id for `id`/`aria-controls`.
  - Add a button id and `aria-labelledby`.

### D28. TextArea `SpellCheckFn` returning false doesn't turn spellcheck off (docs #15)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `view/blocks/fields/text_area.templ:32` uses `spellcheck?={ ta.IsSpellChecked() }`. False omits the
  attribute, and browsers default to on.
- **Fix:** render `spellcheck={ strconv.FormatBool(...) }` when set; make the setting tri-state so an unset value still
  omits it.

### D29. `rules.Time()` rejects `HH:MM` and the time picker's posted value (docs #17)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `core/rules/dates.go:92-105` parses only `15:04:05`. A time-only field posts `0001-01-01THH:MM:SS.000`
  (`static/js/components/date_picker.js:578`).
- **What happens:**
  - `Time()("14:45")` and `Time()("0001-01-01T14:45:00.000")` give "Please enter a valid time".
  - A time field with `.Rules(rules.Time())` refuses every value with a 422.
  - Time fields don't add it implicitly (they use `DateTime()` with the field's parser), so only an explicit
    `rules.Time()` hits this.
- **Fix:** accept `15:04` and `15:04:05`, and parse the picker's layout through the rule context's date parser. Fix
  the comment at `:91`.

### D30. The AlphaDash message leaves out digits (docs #18)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `i18n/translations/en.go:25` (and line 24 of the ar, es, fr, de, pt, zh, ko and ja catalogues) says "Only
  letters, dashes and underscores are allowed". `core/rules/strings.go:75` accepts 0-9, as its comment (`:66`) says.
- **Fix:** "Only letters, numbers, dashes and underscores are allowed", in all 9 catalogues.

### D31. The global `InputDebounceMs` is read when a field is built, not when it is resolved (docs #19)
- **Severity:** low
- **Status:** Confirmed
- **Where:**
  - `core/field/base_form_field_resolvable.go:34` and `core/field/base_form_field_concrete.go:18`.
  - The same pattern: `core/blocks/bfield/select_resolvable.go:44`, `core/table/table_definition.go:156`,
    `core/table/filter/text_filter_resolvable.go:32` and `text_filter_concrete.go:33`.
- **What happens:** with `cfg.InputDebounceMs = 100`, a live field built before `NewIridiumApp(cfg)` (e.g. in a
  package-level `var`) renders `delay:500ms`; built after, `delay:100ms`.
- **Fix:** store "unset" and fall back to `config.Config.GetInputDebounceMs()` while resolving
  (`base_form_field_resolver.go:25`, the select block resolver, and the table and filter resolvers).

### D32. Time-only values carry the zone's LMT offset (docs #26, partly fixed)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `core/field/components/time_resolvable.go:148` (`timeOnlyClock`) builds `time.Date(0, 1, 1, h, m, s, ns,
  location)`. `4a157bb1f` moved the year from 1 to 0, but LMT applies to year 0 too. `clockBound` and
  `parseClockState` (`:131`) do the same.
- **What happens:** with the app `TimeZone` set to America/Toronto, submitting 14:45 stores
  `0000-01-01 14:45:00 -0517 LMT`. `.Clock()` is right, but `.UTC()` gives `20:02:32`, so a driver or JSON encoder
  that converts to UTC shifts the time by an odd amount.
- **Expected:** a zone-less clock that converts cleanly.
- **Fix:** store time-only values in `time.UTC`, as date-only values are (`calendarDate`), and update
  `docs/forms.md:76-81`. Breaking for apps that read `.Location()`: add a line to AUDIT_MIGRATION.md.

### D33. A date-time field's picker allows earlier times on the `MinDate` day (docs #5, residue)
- **Severity:** low
- **Status:** Confirmed
- **Where:** `core/blocks/bfield/time_concrete.go:63` (`pickerDay`). For a field with time, the bound is still passed
  to flatpickr as a day only.
- **What happens:** with `ShowTime().MinDate(time.Now())`, picking 00:01 today is allowed by the picker and refused by
  the server: "Must be after or equal to 2026-10-11 23:17:42". This matches the instant semantics in
  `docs/forms.md:83-84`.
- **Fix:** for a field with time, pass flatpickr a full date-time bound, or `minTime` on the boundary day.

### D34. The generated `CreatePage`/`EditPage` fallback action can never run (docs #21)
- **Severity:** low (dead code, misleading comment)
- **Status:** Confirmed (`form.NewForm[Car](nil).FormHooksArr.Action == nil` is false)
- **Where:**
  - `cmd/alias/templates/pages.go:54,71` check `f.FormHooksArr.Action == nil`.
  - `NewFormLifecycleHooks` always installs a default `Save` action (`core/form/lifecycle.go:65-73`, set at
    `core/form/form_definition_resolvable.go:77`).
  - It is also copied into `core/page/example/login_iridium.go:356,373`.
  - The result is the same (the default saves), but the comment "Without an Action on f, its own copy of f saves the
    record" describes a branch that never runs.
- **Fix:** delete the check and the comment, or track "app set an action" with a flag if it matters. Regenerate the
  aliases.

### D35. The server refuses a submission that includes the repeater's bookkeeping input (docs #1, residue)
- **Severity:** low
- **Status:** Confirmed (raw POST)
- **Where:**
  - Each repeater renders `<input type="hidden" name="Items" data-iridium-structural-trigger="repeater">`
    (`view/core/field/layout/repeater.templ`).
  - `form_state.js` leaves it out of every request (`structuralBookkeepingControl`, `static/js/components/form_state.js:24,174`).
  - The server treats it as undeclared: `core/form/form_state_transport.go:466-470` → 400 "This form can no longer be
    continued".
- **What happens:**
  - A form with any repeater, submitted with that input included, gets a 400. That happens when the JS isn't in the
    request path: a native submit before Alpine/htmx start, or a non-JS client.
  - The same form submitted the way `form_state.js` posts it reaches `Action`, with 0 or 1 rows. A real browser
    against a native server also works at both `a227f6a` and HEAD (row added, typed, submitted, toast shown).
- **Fix:** have `applyCompleteSubmission` ignore controls named by a repeater contract's path or `trigger_path` (they
  carry no value), or don't give the bookkeeping input a `name` (the JS finds it by its data attribute).

### D36. Tables: smaller issues (tables T3, T6-T15)

Each was checked at HEAD:

| ID | Issue | Status | Where | Fix |
|---|---|---|---|---|
| T3 | `ctxTable.TableBulkAction` has no `RefreshTable()`, unlike `Table` (`table.go:16-19`) and `TableRowAction` (`table_row_action.go:35-37`) | Confirmed | `core/context/ctxTable/table_bulk_action.go` | Add `RefreshTable()` that appends the `refresh-table` trigger |
| T6 | No URL or link option on actions. `ActionResolvable.Link()` (`action_resolvable.go:346`) only sets a visual style | Present (API gap) | `ButtonObj.HTMLLink()` exists (`core/blocks/button_resolvable.go:77-86`) but isn't exposed | Add `URL`/`URLFn` (and a new-tab flag) that renders `<a href>`, in menus too |
| T7 | Duplicate column names collapse silently: the first position is kept with the last definition | Confirmed | `core/table/table_definition.go:466-471`, `core/collections/ordered_map.go:62-67` | Assert or log on a duplicate key |
| T8 | `NewColumn` defaults `SortableBool: true` and `WidthStr: "w-4"`, but it is only used in tests. The resolver's default (not sortable) wins, and `WidthStr` is read by no view | Confirmed | `core/table/column/column_concrete.go:28-37`, `column_resolvers.go:27` | Make the defaults agree or delete `NewColumn`; drop `WidthStr` |
| T9 | `RelationshipNameStr` has no setter. Relationship columns do work through dotted keys (`"Region.Name"`), so the field is dead | Present | `core/table/column/column_resolvable.go:16`, `column_resolvers.go:24`, `table_resolvers.go:427-430` | Add `Relationship(name)` or remove the field and document dotted keys |
| T10 | `IconColumn` `ComponentAttributes` replaces the icon's own attributes, so the icon's class is lost | Confirmed | `view/core/table/columns/icon_column.templ:22-24` (`icon.Attributes` replaces the map) | Merge over a copy and append `class` |
| T11 | Image column images can't be enlarged: `ComponentAttributes({"class": ...})` renders a second `class` attribute, which browsers ignore. There is no `object-fit`, and preflight's `max-width: 100%` in a 1px-wide column can squash an image. The "w-4 column" in the report is the dead `WidthStr` | Confirmed (duplicate class); CSS read only | `view/core/table/columns/image_column.templ:22-28` (same pattern in `custom_column.templ:21-22`), `static/iridium.css:2728-2733,3515-3517` | Merge `class`; add `object-fit: cover` and `flex-shrink: 0`; consider `Size()` |
| T12 | `CustomColumn` has no `ClickToCopy`/`MaxTextWidth` | Present, intentional | `tools/generate_builders/templates/resolvable_column_fields.go:61,116` exclude it | Add a comment saying why (no text value) |
| T13 | The `Reorderable` comment says "(default)" but it is off by default | Confirmed | `core/table/table_definition.go:254`; not seeded at `:140-162` | Fix the comment (or seed true; **INPUT**) |
| T14 | The empty-table message uses the select field's `fields.select.no_options` key | Confirmed | `core/table/table_definition.go:158-160` | Add a `ui.table.empty` key in 9 locales |
| T15 | `LoadTableStateUsing`/`SaveTableStateUsing` do nothing without `Persist()`, but their comments say they "opt into server-backed persistence" | Present | `core/table/table_state.go:23,51-55`; comments `core/table/table_definition.go:948,954` | Have the setters turn `Persist` on, or fix the comments |

### D37. Filters: smaller issues (filters F4, F6, F7, F8)

| ID | Issue | Status | Where | Fix |
|---|---|---|---|---|
| F4 | Select `Scrollable()`/`NoScroll()` do nothing; the popover always has `data-scrollable` | Confirmed | `view/blocks/fields/select.templ:94`; `IsScrollable()` (`core/blocks/bfield/select_concrete.go:91`) is never read; setters `core/table/filter/select_filter_resolvable.go:131-139` and the form select `core/field/components/select_resolvable.go:96` | `data-scrollable?={ IsScrollable() }`, defaulting to true |
| F6 | Tab filters ignore `Label`/`Description`/`Tooltip`/`Inline` (the label appears only in the chip), and have no `Disabled`, `Attributes` or `DefaultValue` | Confirmed | `view/core/table/filters/tab_filters.templ`; `core/table/filter/tab_filter_resolvable.go:155-208` | Wrap in the shared filter label wrapper; add the missing setters |
| F7 | A text filter's `Clearable()` (on by default) can't be turned off | Present | `core/table/filter/text_filter_resolvable.go:34,130-133` | Add `Clearable(bool)` or `ClearableFn` |
| F8 | The comment says an explicit empty filter value is honoured, but `?filter[X]=` (and `[]`) is dropped, so the default comes back after a reload or from a shared link. The client also omits empty filters from the URL (`static/js/components/table.js:688`) | Confirmed | Comment `core/table/table_resolvers.go:660-664`; `network/request/table_request.go:297-314` | Fix the comment, or carry a "cleared" set through the request and URL (**INPUT**) |

---

## Doc/comment mismatches

Fix each of these in the same commit as the code, or on its own if the code is right:

- `core/form/form_definition_resolvable.go:181-183` (and `:199-201`): `SchemaColumns` lists keys
  `"default", "sm", "md", "lg", "xl"`. The keys are `xs, sm, md, lg, xl, 2xl` (`core/field/fieldUtil/columns.go:18`),
  and unknown keys are dropped silently: `{"default": 2, "md": 4}` gives one column below md.
- `core/panel/panel_resolvable.go:562-567`: `Panel.SSE()` says it "enables server-sent events". SSE is always
  registered (`registerSSE`, `:508-525`, from `RegisterRoutes`); the method only sets the SSE route's middleware.
- **Naming:** fields set their span with `ColumnSpanFixed`, and layouts with `ColumnsFixed`, while both use
  `ColumnSpan`/`ColumnSpanFn`/`ColumnSpanFull`. For example `core/field/components/input_resolvable.go:566-593`
  versus `core/field/layout/grid_resolvable.go:76-105`, card `:210`, fieldset `:100`, `tab_container_resolvable.go:134`,
  `tab_resolvable.go:160` and `repeater_resolvable.go:488`. These are generated by `tools/generate_builders`: rename
  there, keeping a deprecated alias.
- `cmd/alias/templates/pages.go:52-53,69-70`: see D34.
- `core/field/components/input_resolvable.go:635-637`: `AfterStateUpdated` should say that `Set` doesn't validate
  the target (D23).
- `core/table/column/column_cell.go:20`: says `CellAttributes` go on the `<tr>`. Every column view spreads them on
  the `<td>`.
- `cmd/alias/templates/table.go:53-54`: the `IconColumn` alias comment says "BadgeColumn".
- `cmd/alias/templates/table.go:97-98`: says header actions "will receive the current table's state" (D16).
- `core/table/config/table.go:8,23`: `ActiveFilterFooter`/`BulkActionsFooter` say "above the table", but they render
  below it (`view/core/table/table.templ:933-942`, called at `:519`).
- `docs/table-pagination.md:17`: says custom drivers must use `ctx.PaginationBounds()`. `IDriver.Query`
  (`core/driver/interfaces.go:20`) gets a `driver.Query` whose `Offset`/`Limit` the table already filled
  (`core/table/table_resolvers.go:468-479`).
- `core/table/table_definition.go:254` (`Reorderable`) and `:948,954` (table state): see D36.
- `core/field/layout/repeater/repeater_resolvable.go:155` (`Collapsible`, D13),
  `core/field/layout/tabs/tab_container_resolvable.go:34` (`Label`, D26) and
  `core/field/components/file_upload_resolvable.go:295` (`Visibility`, D5): each promises behaviour that doesn't
  exist.
- `core/field/components/input_resolvable.go:740` (`NoImplicitRules`, D10) and `:97` (`Number`, D11).
- `core/rules/dates.go:91` (`Time`, D29).
- `core/table/table_resolvers.go:660-664` (filter defaults, F8).

## API gaps the docs work around

None of these exist at HEAD. Each is a feature request, so **INPUT**.

- **Rules:** there is no `RequiredIf`, `RequiredWith`, `AcceptedIf`, `DeclinedIf`, `Confirmed`, `UUID`, `MacAddress`,
  `ULID`, `NotRegex` or `Filled`.
  - Translations exist, unused, in `i18n/translations/en.go`: `validation.accepted_if` (`:21`), `accepted_unless`,
    `accepted_with`, `confirmed` (`:39`), `declined_if` (`:47`), `declined_unless`, `filled` (`:58`),
    `required_if` (`:82`), `required_unless`, `required_with` (`:84`), `uuid` (`:92`), `mac_address` (`:93`), `phone`,
    `timezone` and `unique`.
  - There are no keys for `ulid` or `not_regex`.
  - The docs approximate them with `Conditional`, `Same` and `Regex`.
- **Layout and live:**
  - No `ColumnSpanFullFn`.
  - No `LiveOnBlur`: live inputs always use `input changed delay:Nms`.
  - No `AfterStateHydrated`.
  - No "skip blank" option on `AfterStateUpdated`.
- **`FormatStateUsing`:** it exists (`input_resolvable.go:610-621`, and switch, time, range, color, custom), but
  iridium-core's `docs/` doesn't mention it.
- **Tabs:** they don't persist the active tab. `static/js/components/tab_container.js` keeps it in memory; tables use
  localStorage (`static/js/components/table.js:520-589`).
- **Actions:** there is no URL or link option on actions (T6, D36).

## Already fixed

Three of these fixes carry commit dates older than `a227f6a` but are not its ancestors. They reached `main` through
the merges `75bcb481a` and `7efaf7843`.

- **docs #2, action-hook half:** `ctx.Halt` returned from `BeforeAction`, `Action` or `AfterAction` gave a 500.
  - Fixed by `9b703a16a` "Render returned action halts as form rejections" (AUDIT FM120), merged in `ba1b2eaaf`.
  - Now: 422, the form is re-rendered with its draft, and the halt toast is shown (`core/form/halt.go:11`,
    `form_resolvers.go:835-842`).
  - The live-hook half is still open: D8.
- **docs #5:** `MinDate(time.Now())` on a date-only field refused today.
  - Fixed by `bb3e0416f` "Fields: a date-only field keeps its calendar date in every zone" (merge `7efaf7843`). Bounds
    and posted values are both calendar dates (`core/field/components/time_concrete.go:199-216`, `dateBound` `:250`).
  - Residue for date-time fields: D33.
- **docs #24:** `MinLength(3)` alone said "between 3 and 100". Fixed by `f985880e4` "Fields: text inputs have no
  default maximum length" (merge `75bcb481a`).
- **docs #26, partly:** time-only values are now on year 0 (`4a157bb1f`), but the LMT offset remains: D32.
- **T5:** `Can`/`CanFn` now hides the button (`0651f0fc1` "Actions: a button whose action refuses the request is
  hidden").
  - A bulk action's button still shows, because its `Can` needs the selection; the route answers 403. This is
    documented at `core/action/actions/action_resolvable.go:145-151`.
  - `Can` hides, it doesn't disable.
- **F5:** chips show the filter's label (`eeab2306c` "Table: name filter chips by the filter's label").

### Not reproduced / not Iridium bugs

- **docs #1:** "a form with a repeater never reaches Action". Not reproduced at `a227f6a` or HEAD.
  - The same form run natively in a real browser saved as expected: empty, and with a row added.
  - The "200 with an empty form whose `hx-post` is the panel root" is the normal success response. The body is
    re-rendered against the post route and the `Hx-Location` header navigates; it does so for every form.
  - The 400 matches D35 (bookkeeping input posted), or the session loss below.
  - Collapsible: D13.
- **docs #27:** a submit after an upload sometimes gave an empty form, then a 400, in the WASM sandbox. Not an Iridium bug:
  the docs sandbox kept its cookie jar in memory, so a browser-stopped service worker lost the session. **Fixed in
  iridium-specs** (2026-10-12): the jar is saved to Cache Storage and restored on start (`sandbox/bridge_js.go`,
  `public/sandbox/sw.js`).