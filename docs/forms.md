# Forms: validation messages and submitted values

## A rule's error text is shown to the user

When a field's rule fails, the text of the error it returns is shown under the
field, as it is. That holds for Iridium's own rules and for yours: `Rules(...)`,
`rules.Custom(...)` and `ValidateFn(...)`.

So a check that can fail for a reason the user must not see (a database error,
an unreachable service) should log that failure and return a message written
for the user:

```go
components.NewInputResolvable[User, string]("Email").
	ValidateFn(func(ctx *ctxForm.Field[User]) error {
		email, _ := ctx.Get("Email")
		taken, err := users.EmailTaken(ctx.Request.Context(), email)
		if err != nil {
			log.Printf("checking the email: %v", err)
			return rules.NewValidationError("The email could not be checked. Try again.")
		}
		if taken {
			return rules.NewValidationError("That email is already in use.")
		}
		return nil
	})
```

Returning `err` itself would show the database's message to whoever submitted
the form.

## Password fields

A password stays in the browser across live updates, and is available only
during the request that submits it. It is never rendered back or kept in the
server's draft. An untouched empty password does not show a validation error
when another field updates live; a password the user touched, or a form they
submit, still runs its validation rules.

## Number and range steps

The browser only offers the values of a number input that are a whole number
of steps from its minimum, and Iridium checks the same steps on the server.
Give a number input with a `Step` a minimum too (`MinValue`): without one,
the browser counts steps from the input's current value, while Iridium counts
them from 0. A stored value off the steps from 0 (2.5 with a step of 1) then
makes the browser offer values (3.5, 4.5) that the server refuses on the next
save. A range input always has a minimum (`Min`, 0 by default), so both count
from it.

## Line breaks in text areas

Browsers send the line breaks of a text area as CRLF. Iridium stores them as LF
in the form's state, so the model, `ctx.FormModel()` and `ctx.FormValues()`
see LF. A form action reading the raw request (`ctx.Request.FormValue(...)`)
still sees CRLF: read values through the form instead.

## Fields on slice positions

Fields named after the positions of a slice or array (`EnabledServices[0]`,
`EnabledServices[1]`, `EnabledServices[2]`) save one element for each field the
form shows, in position order, whether the user changed it or not: a switch
left off saves `false` and an empty input an empty value, so three switches
with only the first on save `[true false false]`. Positions no field shows
(hidden or disabled fields, or past the last field) keep the record's values.

## Relationships an edit form loads

An edit form asks its driver for the relationships its fields read, and the
GORM driver preloads them with the record: the first segment of a dotted field
(`Make.Name` loads `Make`) and each repeater's rows (`Lines`, with
`Lines.Product` for a `Product.Name` field inside it). A name that isn't a
relationship, such as a serialized slice, is skipped. A repeater whose rows come
from a relationship with another name sets `Relationship(field.Relationship{Name:
"Route.Stops"})`.

## Locked fields in repeater rows

A repeater row is saved from the form's draft, whole. A disabled or read-only
field in a row still runs its rules on save, so a stored value that breaks a
rule added or tightened since (a legacy value, say) refuses the save, and the
user can't change it. Fix such data when you tighten a rule, or keep the field
editable until it is fixed.

A row loaded from the record keeps its stored value in a hidden, disabled or
read-only field. A duplicated row is new, so it copies only what the user may
change and the read-only `Dehydrated` fields (values the server computes from
the row); its hidden, disabled and other read-only fields start as in an added
row, from their defaults. A duplicate can't give a new row an approval or
status the user couldn't set.

## What a submit checks again

A form carries its draft in a sealed checkpoint, valid for
`FormStateTokenLifetime` (8 hours by default) and bound to the form, its route
and record, the panel, the user and their session. A submit, even of a
checkpoint hours old, is checked as it runs: the page's access, the form's
`Disabled` and view operation, each field's hidden, disabled and read-only
state and rules, a select's options, and that each stored file belongs to the
record. So a change of permissions or record state applies to forms already
open.

Two things come from the draft as it was:

- A read-only `Dehydrated` field saves the value the form held, which the
  server set when it rendered the form. Compute a value that must be current
  when it is saved (a price, a status) in the form's `Action`.
- A create form's checkpoint can be submitted again, and creates another
  record each time, as filling the form in again would. A create that must
  happen once checks for an existing record in its `Action`.

## A halted request

`ctx.Halt(msg)` stops the request, shows `msg` in a danger toast and shows the
form again with what the user entered. A halted submit answers as a validation
failure does, 422 with `X-Iridium-Validation: true` (the client needs both to
put the form back), and adds `X-Iridium-Halt: true`, so a test or a client
that isn't htmx can tell the two apart. A halted live update answers 200 with
the same header.

A halted submit's toast says the action failed, with `msg` beneath. A Halt in
a live update, a fill or an upload runs no action, so its toast is titled with
`msg`.

## Key-value fields

A key-value field (`repeater.NewKeyValueResolvable`, `FormKeyValue` in the
generated aliases) edits rows of a key input and a value input, and saves them
into a `[]collections.Pair[string, string]` (`Pair` in the aliases) in the
order they are shown. GORM stores the slice in one column with a serializer:

```go
type Product struct {
	ID         uint
	Attributes []collections.Pair[string, string] `gorm:"serializer:json"`
}

FormKeyValue("Attributes").
	KeyLabel("Attribute").
	ValuePlaceholder("e.g. blue").
	Reorderable()
```

Rows can be added and deleted; with `Reorderable` the user drags them into a
new order. `MinCount` and `MaxCount` bound the number of rows (a maximum of 0
allows none; `repeater.NoMaxCount` lifts the cap), and `KeyRules` and
`ValueRules` add rules to every key or value.

Every row needs a key: an added row the user leaves empty refuses the save
until it has a key or is deleted. So `MinCount(n)` requires at least n pairs,
and with `Deletable(false)` a row added by mistake stays until the form is
reloaded. A key an earlier row uses (ignoring surrounding space) is refused on
the later row, so the pairs always convert to a map. A value may be empty.

The rows are a repeater's rows, so they follow the repeater's rules: a row is
saved from the draft, and a key-value field can't sit inside a repeater.

## Time fields: what a value holds

A time field (`components.NewTimeResolvable`) holds one of three kinds of
value, depending on what it shows:

- **A date** (the default: no `ShowTime`, no `HideCalendar`). The value is a
  calendar date with no time of day and no zone. The field stores it at
  midnight UTC (`2026-03-01 00:00:00 +0000 UTC`) and shows that date whatever
  the app's or the field's zone, so a `DATE` column round-trips unchanged.
  Read the date with `t.UTC().Date()`, not in a local zone: west of UTC,
  midnight UTC is still the day before. A stored time that isn't midnight UTC
  (saved by an earlier version, or by your own code) shows as the date it falls
  on in the field's location, and a save that leaves the date as it was stores
  that time unchanged; a date the user or your code sets is stored at midnight
  UTC.
- **A date and a time** (`ShowTime`). The value is an instant. The user picks
  a wall clock in the field's location (`Timezone`, `Location` or
  `LocationFn`, or the app's `TimeZone`), and the model gets that instant.
- **A time of day** (`ShowTime().HideCalendar()`). The value is a clock with
  no date. The field stores it on 0000-01-01 in UTC, so midnight is not the
  zero time, an empty value stays distinct from 00:00, and converting it to
  UTC keeps the clock. Use only the clock (`t.Clock()`), not the date or the
  zone. A stored value with another
  date (a timestamp column, or a value saved by an earlier version) shows its
  clock, and a save that leaves the clock as it was stores it unchanged.

`MinDate`, `MaxDate` and the date rules (`DateAfter`, `DateAfterOrEqual`,
`DateBefore`, `DateBeforeOrEqual`, `DateEquals`) follow the same kind: dates
are compared as dates, a time of day as a clock, and an instant as an instant
in the field's location. On a date field, `DateAfterOrEqual(time.Now())`
accepts today. The picker of a field with a time gets `MinDate` and `MaxDate`
with their time, to the minute (or second) it can pick, so it offers no time
on the bound's day that the server refuses.
