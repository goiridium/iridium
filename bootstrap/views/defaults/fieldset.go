package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	fieldsetCore "github.com/asosick/iridium/core/fieldset"
	fieldsetView "github.com/asosick/iridium/view/fieldset"
)

func fieldsetViews() {
	bootstrap.RegisterNamedView[fieldsetCore.TextConcrete](
		views.TextFieldSet,
		func(u fieldsetCore.TextConcrete) (templ.Component, error) {
			return fieldsetView.NewText(u).Component(), nil
		},
	)

}
