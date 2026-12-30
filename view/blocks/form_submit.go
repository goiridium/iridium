package blocks

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// FormSubmit is what a form tells the fields and layouts it renders about
// its submit button, for a layout that can show it (a wizard): the button's
// label, and whether that layout is to show it.
type FormSubmit struct {
	Label string
	Shown bool
}

// ISubmitLayout is a resolved layout that can show the form's submit in the
// place of the form's footer, as a wizard does on its last step. The form
// gives its submit to the only one directly in its schema. Beside another, or
// deeper in the form (in a tab, a card, a repeater's row), a layout may be out
// of sight or repeated, so the form's footer keeps the submit.
type ISubmitLayout interface {
	ShowsFormSubmit()
}

type formSubmitKey struct{}

// WithFormSubmit renders its children knowing the form's submit.
func WithFormSubmit(submit FormSubmit) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templ.GetChildren(ctx).Render(context.WithValue(templ.ClearChildren(ctx), formSubmitKey{}, submit), w)
	})
}

// FormSubmitOf returns what the form rendering ctx says about its submit:
// shown, without a label, when there is no form.
func FormSubmitOf(ctx context.Context) FormSubmit {
	if submit, ok := ctx.Value(formSubmitKey{}).(FormSubmit); ok {
		return submit
	}
	return FormSubmit{Shown: true}
}
