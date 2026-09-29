# Views (templ), later with CSP

Every `.templ` view (`files.txt`, 77 files). Some were read in round 1 and sections 1–4 (check the "Files read"
tables in `audit-notes/*.md`); read the rest in full.

## Reviewer scouting now (idle time during section 5)

Record suspects as `SC-<n>` in `review.md` here, with evidence and a suggested test (templ render tests in the view
packages, or the Chromium e2e config). Look for: escaping (attributes, URLs, `templ.Raw`/`@templ.Raw`, JSON in
attributes, values placed in Alpine/HTMX attributes), nil dereferences on optional values, hidden/disabled state
rendered inconsistently with the server's checks, accessibility basics (labels tied to inputs, buttons with names,
focus handling in modals), translations missing in views (hard-coded English). Keep CSP-specific findings in a
separate list at the end: they add to `audit-notes/pair/deferred-csp-inventory.md`.
