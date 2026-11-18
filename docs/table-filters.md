# Table filters

## How a filter matches

A filter's value reaches the table's driver as the filter's name and the
values the user picked. Without a query of your own, both built-in drivers
match the field of the same name exactly, comparing in the field's type: a
select, tab or switch filter finds the rows holding the picked value. A text
filter also matches only the exact text, and a time filter needs a query of
its own (the drivers refuse to compare times by default).

For a partial or case-insensitive match, a date range, or a field through a
relation, register the filter's query on the driver:

```go
cities := gormdriver.New[City]().
	WithFilter("Name", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
		return query.Where("LOWER(name) LIKE LOWER(?)", "%"+filter.Get()+"%")
	})
```

(`slicedriver` has the same `WithFilter`.) Match modes chosen by the filter
type (contains for text, a parsed range for time) are planned for a later
release.

A table whose driver is fixed (not `DriverFn`) asks it, when the table's routes
are registered, whether it can apply each filter: a filter naming no field of
the model (with the slice driver) or a time field without a query of its own
stops the app in development and is logged in production. In development a
failed table request also answers with the driver's message.

A time filter in range mode sends its two dates as two values, and a single
day picked on its own as that day twice; read them with
`filter.Range()`, which also splits the "2026-01-01 to 2026-01-31" form older
links carry:

```go
WithFilter("CreatedAt", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
	from, to, ok := filter.Range()
	if !ok {
		return query
	}
	return query.Where("DATE(created_at) BETWEEN ? AND ?", from, to)
})
```

A request carries at most 20 filters. A filter that takes several values
sends them as one JSON array, of which the table keeps the first 100, and
every value is cut to `request.MaxLength` bytes (255).

## Defaults and date bounds per request

A filter's default is applied on the table's first load, before the driver,
`DriverFn` and every callback run. `DefaultValueFn` and `DefaultValueArrFn`
resolve it for each request, so a default such as today's date stays current
in a long-running server. A time filter's `MinDateFn`, `MaxDateFn` and
`WhitelistDatesFn` resolve the picker's bounds the same way, for example to
offer only the days a log has entries for:

```go
TimeFilter("Date").Pinned().
	DefaultValueFn(func(ctx *ctxDriver.Column) string { return time.Now().Format("2006-01-02") }).
	WhitelistDatesFn(func(ctx *ctxDriver.Column) []time.Time { return daysWithEntries(ctx) })
```

A static `MinDate`, `MaxDate` or `WhitelistDates` replaces an earlier callback.

## Toolbar alignment

Pinned filters align their control rows along the bottom of each toolbar line.
Inline labels and compact switches use the same minimum row height as inputs,
so a label above another filter does not move its neighbours out of alignment.

## Disabled and hidden filters

- A **disabled** filter (`Disabled`, `DisabledFn`) is shown but can't be
  changed. The table ignores any value a request, a link or a stored table
  state gives it and applies its default, or no value. A disabled filter with
  a default can keep a user to one scope.
- A **hidden** filter (`Hidden`, `HiddenFn`) has no control, but still takes
  the value a request gives it: a field with `Broadcast()` elsewhere on the
  page, or a link into the table, sets it.

## Filters are not access control

The table's listing drops a select or tab filter value that isn't among the
options offered for the request (or is a disabled option), as if the filter
weren't set. A filter without options, such as a hidden one that a field
broadcast sets, takes any value. A request can still leave any filter out, and a `DriverFn` and
table action routes read the table state as the request sent it. Scope the
rows a user may see in the driver: `DriverFn` returning a driver scoped to the
user, or `WithGlobalQuery`. A disabled filter keeps the table's own listing to
its default, but not a `DriverFn` or an action that reads the request's
filters.
