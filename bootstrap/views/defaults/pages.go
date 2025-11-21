package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	new2 "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/view/pages/example"
	new3 "github.com/iridiumgo/iridium/view/pages/new"
)

func pageViews() {
	bootstrap.RegisterNamedView[new2.BasePageInstance](
		views.BasePage, func(u *new2.BasePageInstance) (templ.Component, error) {
			if u.Content == nil {
				return templ.NopComponent, nil
			}
			return new3.NewBasePage(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedView[panel.PanelPageInstance](
		views.PanelPage, func(u *panel.PanelPageInstance) (templ.Component, error) {
			return new3.NewPanelPage(u).Component(), nil
		},
	)

	// Login Page
	bootstrap.RegisterNamedView[form.FormConcrete](
		views.PageLogin, func(u *form.FormConcrete) (templ.Component, error) {
			return example.NewLogin(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[form.FormConcrete](
		views.PageLoginForm, func(u *form.FormConcrete) (templ.Component, error) {
			return example.NewLogin(u).Form(), nil
		},
	)
}
