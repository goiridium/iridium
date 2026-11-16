# Table pagination and live updates

Iridium tables use page-and-offset pagination. Infinite scrolling keeps a bounded window of pages in the browser and live refreshes re-query only that retained window. The default maximum is ten client pages, while the server refuses to materialise more than `request.MaxPerPage` rows for one refresh.

## Keyboard

A table takes these keys when focus is inside it, or anywhere on a page that holds only one table. Text inputs, selects and open modals keep them.

| Key | Paginated table | Infinite table |
|---|---|---|
| Left arrow, Page Up | Previous page | Page Up scrolls up by the visible rows |
| Right arrow, Page Down | Next page | Page Down scrolls down by the visible rows |
| Home | First page | Scrolls to the first row, reloading page 1 if the window has moved past it |
| End | Last page | Scrolls to the last row, reloading at the last page if the window hasn't reached it |

## Deterministic ordering

Every result used across page boundaries must have a total order. Iridium preserves compound-sort priority with the `sort_order` request value and automatically appends the model primary key to GORM and slice-driver table sorts. The ID uses the direction of the final active sort.

For example, a requested `ORDER BY StartsAt DESC` becomes logically equivalent to:

```sql
ORDER BY starts_at DESC, id DESC
```

The ID prevents equal `StartsAt` values from changing relative order between requests. GORM global ordering is also followed by the primary key. A `SliceDriver.GlobalQuery` callback returns an already ordered sequence, so that callback remains responsible for using the model ID when its own comparator can return equal values.

A driver gets the page to load as the `Offset` and `Limit` of the `driver.Query` passed to `Query`, which the table computes from the request (`ctx.PaginationBounds()` gives the same values in a table callback). Use them rather than calculating an offset from `TableRequest.Page` and `TableRequest.PerPage`.

## Concurrent requests

Live refresh and infinite-page requests are mutually exclusive. An SSE event received while a page is loading queues one trailing refresh. Starting a live refresh disconnects the infinite-scroll observers until the refreshed rows settle.

Every managed table request carries an increasing `request_generation`. The server echoes it in `X-Iridium-Table-Generation`; the stable Alpine table controller rejects any response older than the most recently issued request before HTMX swaps it into the DOM. This prevents a slow response based on older filters or older data from replacing newer table content.

Mutation events should issue a table sync after the mutation commits. Repeated sync events coalesce into one trailing request, so bursts reconcile to the newest committed state without running one query per event.

## Scroll position

A search, filter, sort or page change replaces the table's rows. When the new result is shorter, the table keeps its height (the table root gets `data-held-height` and a `min-height`) until that space is out of view, so the page doesn't shorten under the reader and the browser doesn't pull the scroll position away from the table. Scrolling the space out of view, or leaving the page, gives it back. Live refreshes and infinite scrolling keep the rows in view by their own means.

## Offset pagination guarantees

After a live refresh settles, every retained page was produced from one query using the current search, filters, and compound sort. Inserts or deletions before the retained range can change which records belong to those page numbers, but the retained result remains ordered and scrolling in either direction continues from the current dataset.

Offset pagination does not provide snapshot isolation across separate HTTP requests. A high-write dataset can change between a page request and the following page request. Request generations prevent stale response ordering, but they do not turn two database queries into one snapshot.

This model is appropriate for administration tables where live refresh provides prompt reconciliation and users do not require an immutable traversal of a rapidly changing dataset.

## Cursor pagination

Use cursor pagination when a traversal must not skip or duplicate records while concurrent writes continue. A cursor must represent the complete effective sort tuple, including the automatic ID tie-breaker:

```text
(starts_at, id)
```

For descending traversal, the next query is conceptually:

```sql
WHERE starts_at < :starts_at
   OR (starts_at = :starts_at AND id < :id)
ORDER BY starts_at DESC, id DESC
LIMIT :limit
```

The cursor should be opaque to the browser, bounded in size, authenticated if it carries sensitive state, and validated against the current filter/search/sort signature. Backward traversal reverses the comparison and query order, then restores display order before rendering.

Iridium does not silently treat an offset or row ID as a cursor. A row ID alone is insufficient when another column controls ordering, and custom sort callbacks may use expressions that cannot be reconstructed from a model field. A future cursor-capable driver contract must therefore expose both the effective sort tuple and its before/after predicate. Until that contract is selected explicitly, infinite tables retain the bounded offset behaviour described above.

Choose cursor pagination for high-frequency feeds, audit-grade traversal, or workflows where seeing every matching record exactly once is a requirement. Choose the bounded offset window for ordinary operational and administration tables where the newest committed view is authoritative.
