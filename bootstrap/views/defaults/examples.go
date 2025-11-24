package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/view/defaults/pages"
)

func exampleViews() {
	bootstrap.RegisterNamedView[*form.FormConcrete](
		views.PageLogin, func(u *form.FormConcrete) (templ.Component, error) {
			return pages.NewLogin(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*form.FormConcrete](
		views.PageLoginForm, func(u *form.FormConcrete) (templ.Component, error) {
			return pages.NewLogin(u).Form(), nil
		},
	)
}
