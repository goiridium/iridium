# Section 1: finish round 1 (verify, secure, review)

Base: `audit/hardening` @ `e387ce6` (round 1 merged; `go test ./...` clean under TZ=UTC, JS 368 passing).
Implementer branch: `audit/s1-followups` · notes: `audit-notes/s1-followups.md` · new finding IDs: `S1-<n>`
(keep round 1 temp IDs such as FORM-2 or FLD-7 when you finish those).
Round 1 details: `audit-notes/{form,formstate,fields,tables,pages}.md`. Shared files: this directory
(`commits.md`, `review.md`).

## Implementer, in this order

1. **Pending forms fixes (four P1).** `audit-notes/pending/form-unverified.patch` holds 5 commits written on top of
   the old `audit/r1-form` tip but never compiled or run (the machine was overloaded): FORM-2 (P1, a cleared optional
   date saves year 1), FORM-3 (P1, a committed save is revalidated and answered 422: duplicate-create risk), FORM-4
   (P1, a custom action's promoted uploads are deleted after it succeeds), FORM-5 (P1, a locked upload field makes
   every save answer 400), FORM-6 (P2, a form disabled while open answers 500). Apply them one at a time
   (`git am -3 <patch>` stops at each conflict; or split the mbox). For each: its regression test must fail on the old
   code with the documented symptom and pass with the fix, and `go test ./core/form/...` must stay green. Keep what
   verifies, correct what doesn't (and say so in the notes). Finish by deleting the patch file in a commit.
2. **Security.**
   - FORM-12 (confirm first, P1 if real): if the model's ID field has a `form` tag and the form has an editable field
     on it, can the submitted body's ID win over the route's record ID, so a user saves into another record? Test it
     over HTTP on an edit form; if real, the route ID must always win.
   - FLD-7 (P1): a remote-search select (`SearchResultsUsing`) accepts and saves any submitted key. Fix per the sketch
     in `audit-notes/fields.md` (unknown keys rejected unless `ValidateKey` or an `OptionLabelFromValue` lookup accepts
     them). This is an allowed breaking change: list it with its migration.
   - PGS-9 (**decided by the owner**: "Hidden means prevent the routes"): a hidden widget's routes are refused, so a
     hidden table widget no longer serves its rows. Hidden can be per user (`HiddenFn`), so evaluate it per request on
     every route the widget registers (middleware or a `Can`-style check), answering like a failed action `Can`.
   - FLD-10 (P1): `FileRules(...)` is never enforced. Enforce them on the server.
   - PGS-10 (P2): the 401 error page panics (nil component); fix in all six error pages as sketched.
3. **Suspected bugs: confirm with a test, then fix.** FST-11 = FORM-11 (P1?, a create form that re-renders after
   saving answers 400 to the next request; decide the contract from the code and docs, or INPUT if it's genuinely a
   UX choice), FORM-8 (P1?, removing a stored upload deletes the file before the form is saved), FORM-9 (P1?,
   reordering repeater rows that hold uploads fails the file ownership check on save), FST-12 (P2?, `ctx.Save()` for a
   model without an ID stores it, then errors), FORM-7 (P2, a record deleted while its form is open answers 500
   instead of 404; test in `/tmp/claude-0/-home-user-iridium/5ee30398-bb66-5612-947b-e3d4ce48ba82/scratchpad/form_state_change_status_test.full`),
   FLD-13 (P1?, `rules.Step` counts from 0 while the browser counts from min), FLD-15 (P2, hidden custom fields render
   inside wizard steps), TBL-6 (P3, `GET <slug>/table` always answers 500).
4. **Carry-overs:** FM9 (test in `audit-notes/pending/fm9_repeater_row_path_test.go.txt`, sketch in `form.md`), the
   FM19 wiring in `core/form` (formstate notes, "Out of area"), FORM-10 (select `SetArr` inside a repeater asserts),
   FST-6 / FST-7 (nil guards). Delete `audit-notes/pending/` once it's empty.
5. **Everything the reviewer raises** (RV and SC items).

Not in this section: CSP (section 2), the Widget API and other pages flags (section 3), P3 flags not listed above.

## Reviewer, in this order

1. **Second-reader review of the 23 round 1 fixes** (never reviewed). Their regression tests and observed old-code
   failures are in each area's notes, "Regression verification". Do the P1 and security ones first:
   `08efb3a` FORM-1 (edit save rebuilt unseen fields), `e845d86` FST-1 (same-named nested repeater),
   `17ca55a` FST-2 (morph `setAttribute` on `@click`: htmx extension), `149e92c` FLD-1 (time defaults zone),
   `7f961ec` FLD-2 (time-only drift), `868003f` TBL-5 (inline edit of an excluded column), `b473259` PG1 (403 page),
   `91395ef` PG2 (CanAccess composes), `a50bcbd` (sub-route middleware order), `4ebd5b5` (slug parameter names),
   `7900464` (root page catch-all). Then the rest: `2f7bdf6`, `f2bd2ad`, `daae0c9`, `08e145b`, `6a829f5`, `b49c54c`,
   `5fc59d9`, `4085ef7`, `c85b1d6`, `28253b3`, `a2d34bd`, `39391fe`.
2. **Review each implementer commit** as it appears in `commits.md`.
3. **Search, when nothing is waiting for review:** the round 1 files still Partial or unread per the notes (fields:
   the switch, text area, native select, file upload and custom field views in `view/blocks/fields`; anything marked
   Partial in the five notes files). Then start the section 2 inventory: for every `.templ` view, list what would break
   under a strict CSP with `config.CSPMode = true` (inline `<script>`/`<style>` without the request nonce, inline event
   handlers, `style=` attributes, Alpine expressions the Alpine CSP build can't evaluate (object literals, calls with
   arguments, assignments), `hx-on`, `js:` values, evaluated trigger filters), with file:line, into
   `../s2/csp-inventory.md`. That inventory is search-only: no fixes.
