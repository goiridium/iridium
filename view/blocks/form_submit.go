package blocks

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// FormSubmit is what a form tells the fields and layouts it renders about
// its submit button, for a layout that renders a submit of its own (a
// wizard): the label, and whether the form shows a submit at all.
type FormSubmit struct {
	Label string
	Shown bool
}

type formSubmitKey struct{}

// WithFormSubmit renders its children knowing the form's submit.
func WithFormSubmit(submit FormSubmit) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return templ.GetChildren(ctx).Render(context.WithValue(templ.ClearChildren(ctx), formSubmitKey{}, submit), w)
	})
}

// FormSubmitOf returns the submit of the form rendering ctx: a label and
// shown, with no form.
func FormSubmitOf(ctx context.Context) FormSubmit {
	if submit, ok := ctx.Value(formSubmitKey{}).(FormSubmit); ok {
		return submit
	}
	return FormSubmit{Shown: true}
}
