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

## Locked fields in repeater rows

A repeater row is saved from the form's draft, whole. A disabled or read-only
field in a row still runs its rules on save, so a stored value that breaks a
rule added or tightened since (a legacy value, say) refuses the save, and the
user can't change it. Fix such data when you tighten a rule, or keep the field
editable until it is fixed.
