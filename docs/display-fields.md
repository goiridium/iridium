# Display fields

Display fields show a record's values in place of inputs: as text, badges,
icons, images, colour swatches, a table of key-value pairs, or a list of
related items. They are in `core/field/display`, and the generated aliases
name them `Display...`, as form fields are `Form...`.

A display field sits in a form's schema like any field. Grids, cards,
fieldsets, tabs and wizards lay it out, `ColumnSpan` and `Hidden`/`Visible`
work as they do for fields, and a form can mix display fields with inputs (a
status badge above an edit form, say). A view page is a form of display fields
on a record page:

```go
details := form.New[Order](d).Schema(
	layout.NewCardResolvable[Order]("Summary").SchemaColumnsFixed(3).Schema(
		display.NewTextResolvable[Order]("Reference").Copyable(),
		display.NewBadgeResolvable[Order]("Status").VariantFn(statusVariant),
		display.NewTextResolvable[Order]("Total").Money("CAD"),
		display.NewTextResolvable[Order]("PlacedAt").Label("Placed").DateTime(),
		display.NewIconResolvable[Order]("Paid"),
	),
	display.NewRepeaterResolvable[Order]("Lines").Schema(
		display.NewTextResolvable[Order]("Product"),
		display.NewTextResolvable[Order]("Quantity").Numeric(),
	),
)

panel.NewPanelFormRecordPage[Order]("View", "{id}/view", details).
	Operation(enum.FormOperationView.String())
```

With the aliases: `DisplayText("Reference")`, `DisplayBadge("Status")` and so
on.

## Read-only

A display field is filled from the record like a field, and never saved. A
form holding display fields saves like any other: the browser sends nothing for
them, and only the form's inputs are saved.

- A submission carrying a value for it is refused; the record keeps its value.
  It is a read-only custom field underneath.
- `DisplayKeyValue` and `DisplayRepeater` are a disabled key-value field and a
  disabled repeater underneath, so the server refuses adding, removing or
  reordering their rows.
- `State`, `StateArr` and `Format` run when the field renders, not while the
  form validates or saves, so they can do work a save shouldn't pay for.

Display fields aren't access control: everything they show is in the page.
Leave out what a user may not see with `HiddenFn`, or don't load it.

## Values

A display field shows the value at its name, as a field with that name would
hold it. A slice field shows each item on its own (one per line as text, a row
of badges). Blank values are skipped; a field with nothing to show shows its
`Placeholder`, or nothing.

- A dotted name shows a related record's value, and loads the relation as a
  field or column on it does: `DisplayText("Customer.Name")`,
  `DisplayBadge("Customer.Tier")`. With no related record, the field shows its
  `Placeholder`. `DisplayRepeater("Lines")` loads a has-many relation's rows;
  name another relation with `Relationship`. A save never writes to a related
  record through a display field.
- `StateFn(fn)` shows a computed value in place of the record's, such as one
  worked out from several fields; `StateArrFn(fn)` shows several.
- `FormatFn(fn)` turns each value into the text shown for it, such as a status
  code into its name. A badge's variant and colour and an icon are still picked
  from the value itself.

## The fields

| Field | Shows | Options |
|---|---|---|
| `DisplayText` | Text | `Numeric()`, `Money("USD")`, `Date()` / `DateTime()` with an optional Go layout, `Limit(n)` (full text in its title), `Prefix` / `Suffix`, `Bulleted()`, `URL(fn)` and `OpenURLInNewTab()`, `Copyable()` |
| `DisplayBadge` | Each value as a badge, styled like a badge column's | `Variant` / `VariantFn` (`display.BadgePrimary`, `BadgeSecondary`, `BadgeDestructive`, `BadgeOutline`, `BadgeSuccess`, `BadgeWarning`, `BadgeInfo`), `Color` / `ColorFn` (a colour or CSS declarations), `Icon` / `IconFn`, `Copyable()` |
| `DisplayIcon` | Each value as an icon; a bool shows a green check or a red cross with no options | `Icon` / `IconFn`, `Tone` / `ToneFn` (`display.ToneSuccess`, `ToneWarning`, `ToneDanger`, `ToneInfo`, `TonePrimary`, `ToneMuted`), `Size` |
| `DisplayImage` | Each value as an image | `URL(fn)` (a stored path into its address), `Alt` / `AltFn`, `Size("sm"…"xl")`, `Circular()` |
| `DisplayColor` | A swatch beside each colour's text | `HideText()`, `Copyable()` |
| `DisplayKeyValue` | A `[]collections.Pair[string, string]`, as `FormKeyValue` edits it, as a table | `KeyLabel`, `ValueLabel`, `Placeholder` |
| `DisplayRepeater` | Each item of a slice or has-many field with the display fields in its `Schema` | `Schema`, `SchemaColumns`, `Relationship`, `Placeholder` |

Every field also has `Label`, `Tooltip`, `Description`, `Inline()` (label
beside the value), `Hidden` / `Visible`, `ColumnSpan...`, `Attributes` (on the
element holding the value) and the `...Fn` variants. `DisplayKeyValue` and
`DisplayRepeater` have the layout subset: `Label`, `Hidden` / `Visible`,
`ColumnSpan...` and `Attributes`.

## Formatting

- **Numbers and money** use the request's locale: `1234567.5` shows as
  `1,234,567.5` in English and `1.234.567,5` in German. `Money` uses the
  currency's usual decimals (two for USD, none for JPY) and puts the symbol
  first in every locale. A value that isn't a plain decimal is shown as it is.
- **Dates** use a Go layout (`display.DateLayout`, `2 Jan 2006`, and
  `display.DateTimeLayout` without one). `DateTime` shows the time in the
  app's time zone (`config.TimeZone`). `Date` shows a date stored without a
  time (at midnight UTC, as a date field stores it) as that date, so it
  doesn't fall on the day before in a zone behind UTC; any other time shows
  its date in the app's zone. Month and day names are English; use `State` to
  show them in the reader's language. A value that isn't a time is shown as it
  is.
- **Links** from `URLFn` refuse unsafe schemes (`javascript:`); `OpenURLInNewTab`
  adds `rel="noopener noreferrer"`.
- **Images** load under the panel's content security policy, which allows the
  app's own origin and `data:` URLs only. Serve other images through the app.

## Overriding a view

Each field renders through a named view that is the same for every model, so
one override changes it everywhere: `views.DisplayText`, `DisplayBadge`,
`DisplayIcon`, `DisplayImage`, `DisplayColor`, `DisplayKeyValue` and
`DisplayRepeater`, with `*display.TextConcrete` and so on as their data.
