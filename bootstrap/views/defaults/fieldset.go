package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	fieldsetCore "github.com/iridiumgo/iridium/core/fieldset"
	fieldsetView "github.com/iridiumgo/iridium/view/fieldset"
)

func fieldsetViews() {
	bootstrap.RegisterNamedView[*fieldsetCore.TextConcrete](
		views.TextFieldSet,
		func(u *fieldsetCore.TextConcrete) (templ.Component, error) {
			return fieldsetView.NewText(u).Component(), nil
		},
	)

}
