# Section 7 (later): remaining JS, then CSP

This is the browser-side section that comes after the Go sections: every hand-written `static/js` file not yet read
in full, then the CSP work (owner requests 1 and 2; inventory in `audit-notes/pair/deferred-csp-inventory.md`).

## Reviewer scouting now (idle time during section 4)

`files.txt` next to this file lists all 61 files. Skip the ones already read in full: check the "Files read" tables in
`audit-notes/*.md` (round 1: `form_state.js`, `form.js`, `live_request.js`, `field_values.js`, `table.js`,
`table_sort.js`, `table_row_check.js`, `wizard.js`, `form_card.js`, `validation_message.js`, `layouts/repeater.js`;
sections 1–3: `modal.js`, `select.js`, `file_upload.js`, `utils/shortcut.js`, and whatever else the notes mark Full).
Read the rest in full and record suspects as `SC-<n>` in `review.md` here, with evidence and a suggested test (JS
tests in `test/js`, run with `node --test`; browser behaviour with the Chromium e2e config).

Look for: listeners, timers and observers that leak across HTMX swaps; state restored from localStorage or the URL
without validation; `innerHTML` or attribute values built from server or user data (XSS); race conditions between
requests and swaps; SSE reconnect and event handling; date/time handling in the browser's time zone vs the field's;
keyboard and focus traps; anything that only works in the non-CSP Alpine build. Record CSP-specific findings
separately at the end of `review.md` (they feed the CSP work).
