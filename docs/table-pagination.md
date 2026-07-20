# Table pagination and live updates

Numbered Iridium tables use page-and-offset pagination. Infinite tables use driver-owned keyset cursors and keep a bounded window of cursor pages in the browser. The default maximum is ten client pages, while the server refuses to materialise more than `request.MaxPerPage` rows for one refresh.

## Deterministic ordering

Every result used across page boundaries must have a total order. Iridium preserves compound-sort priority with the `sort_order` request value and automatically appends the model primary key to GORM and slice-driver table sorts. The ID uses the direction of the final active sort.

For example, a requested `ORDER BY StartsAt DESC` becomes logically equivalent to:

```sql
ORDER BY starts_at DESC, id DESC
```

The ID prevents equal `StartsAt` values from changing relative order between requests. GORM global ordering is also followed by the primary key. A `SliceDriver.GlobalQuery` callback returns an already ordered sequence, so that callback remains responsible for using the model ID when its own comparator can return equal values.

Offset drivers must use `ctx.PaginationBounds()` rather than calculating an offset directly from `TableRequest.Page` and `TableRequest.PerPage`.

## Concurrent requests

Live refresh and infinite-page requests are mutually exclusive. An SSE event received while a page is loading queues one trailing refresh. Starting a live refresh disconnects the infinite-scroll observers until the refreshed rows settle.

Every managed table request carries an increasing `request_generation`. The server echoes it in `X-Iridium-Table-Generation`; the stable Alpine table controller rejects any response older than the most recently issued request before HTMX swaps it into the DOM. This prevents a slow response based on older filters or older data from replacing newer table content.

Mutation events should issue a table sync after the mutation commits. Repeated sync events coalesce into one trailing request, so bursts reconcile to the newest committed state without running one query per event.

## Numbered pagination guarantees

Each numbered page is internally ordered, but separate offset requests do not share snapshot isolation. Inserts or deletes ahead of a later page can shift its offset.

Offset pagination does not provide snapshot isolation across separate HTTP requests. A high-write dataset can change between a page request and the following page request. Request generations prevent stale response ordering, but they do not turn two database queries into one snapshot.

This model is appropriate for ordinary administration tables where each page is replaced as a unit and users do not require an immutable traversal of a rapidly changing dataset.

## Cursor pagination

Infinite scrolling requires `driver.ICursorDriver`. A cursor represents the complete effective sort tuple, including the automatic ID tie-breaker:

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

Iridium's built-in GORM and slice drivers issue bounded, opaque-to-the-browser cursors and validate them against the current filter, search, and effective sort signature. The browser never constructs a cursor. Backward traversal reverses the comparison and query order, then restores display order before rendering.

Iridium does not treat an offset or row ID as a cursor. A row ID alone is insufficient when another column controls ordering. Infinite tables therefore fail explicitly when their driver does not implement `driver.ICursorDriver`. The built-in drivers also reject custom sort callbacks, and GORM rejects `ORDER BY` clauses added outside the table sort, because neither exposes a reconstructable keyset predicate. Applications using those orders must provide a cursor-capable custom driver.

Keyset cursors prevent duplicate or skipped rows caused by inserts and deletes ahead of a settled boundary. They do not freeze the database. If an existing row's active sort value changes, that row can move across a cursor; a live table refresh reconciles the retained window to the newest committed view.

An audit-grade traversal must additionally bind the cursor to an immutable database snapshot, temporal/versioned table, or materialized export. That capability belongs to the cursor driver because keeping a transaction open across HTTP requests is database- and deployment-specific. Use ordinary infinite tables for operational views; use a snapshot-capable custom driver when every historical matching row must be visited exactly once.
