# Section 4: Widget API (owner request 3) + pages leftovers (Go)

Implementer branch: `audit/s4-widgets-pages` (off `audit/hardening` after section 3 merged) · notes:
`audit-notes/s4-widgets-pages.md` · new finding IDs: `S4-<n>`. Shared files: this directory (`commits.md`,
`review.md`). The pages, panels and widgets code was read in full in round 1 (`audit-notes/pages.md`); re-read what
you change and its callers.

## 1. Owner request 3: Widget API style (approved breaking change)

Widget builders use `SetName`, `SetHidden`/`SetHiddenFn`, `SetLazyLoad` while fields and pages use `Label`/`LabelFn`,
`Hidden`/`HiddenFn`/`Visible`/`VisibleFn` and generated builders (`tools/generate_builders`). Align widgets with the
rest; replace the old names (no deprecated wrappers); remove builders that do nothing. The round 1 plan (in
`audit-notes/pages.md`, "Left to do") is the starting point:
- generate, per widget type (chart, stats, table, form), `Label`/`LabelFn` and `Hidden`/`HiddenFn`/`Visible`/`VisibleFn`
  in field style, returning the concrete widget type so chains keep their type; the callback context is the widget's
  (`*ctxWidget.Widget`; chart's own `Context` where it has one);
- remove `SetName`/`SetNameFn`/`SetHidden`/`SetHiddenFn`/`SetLazyLoad`/`SetLazyLoadFn` from `WidgetResolvable`, chart's
  `WidgetName`/`WidgetNameFn`, the lazy-load field/getters/resolver line (WG1: lazy loading was never implemented),
  and the unused concrete setters;
- storage and getters follow the field convention (`LabelStr`, `HiddenBool`, `GetLabel()`); update `chart.templ`, the
  page widget resolution (hidden widgets still refuse their routes per Q4), tests and docs;
- **decided by the lead:** `Label` goes on every widget type, not just the chart (consistent API; custom widget views
  can show it).
List every rename/removal under Breaking changes with a one-line migration. Check `docs/`, `README.md`,
`core/page/example`, `test/e2e/server`, `test/integration` for callers.

## 2. Pages leftovers (from round 1 and later sections)

- PGS-11 (P3): `PanelMiddleware`/`AuthMiddleware` docs state the wrong run order.
- PGS-12 (P3): resource sub-pages and nav-group children are always registered on the auth tier, so their
  `SkipAuth`/`SkipPanel` settings are ignored.
- PGS-13 (P3): registering the same page or resource in two panels double-prefixes its action routes (not idempotent).
- PGS-14 (P3): `StatsWidgetResolvable.Component(w, r)` renders nothing.
- PGS-15 (P3): remove the dead `view/core/widgets/chart2.templ` demo.
- L2 (P3): nav hrefs for patterned slugs (`{team}`) render literally; L3 (P3): nav cycle guard for custom `IPanelNav`.
- S1-1 (P3, section 1 flag): the chart widget's route is unreachable (see `audit-notes/s1-followups.md`).
- sec6 SC-10 (P3): the `ViewPage` helper in `core/page/panel/template` disables a form it shares with `EditPage`, so
  the edit page can't save (details in `pair/sec6/review.md`).
- S3-6 (P2?, section 3 flag): disabled or read-only repeater row fields save their draft value without their rules
  running (details and fix sketch in `audit-notes/s3-rules-actions.md`). Prove it first.
