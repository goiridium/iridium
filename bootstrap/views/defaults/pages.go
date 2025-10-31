package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	"github.com/iridiumgo/iridium/core/page/new/panel"
	new3 "github.com/iridiumgo/iridium/view/pages/new"
)

func pageViews() {
	bootstrap.RegisterNamedView[*new2.BasePageInstance](
		views.BasePage, func(u *new2.BasePageInstance) (templ.Component, error) {
			if u.Content == nil {
				return nil, nil
			}
			return u.Content, nil
		},
	)

	bootstrap.RegisterNamedView[*panel.PanelPageInstance](
		views.PanelPage, func(u *panel.PanelPageInstance) (templ.Component, error) {
			return new3.NewPanelPage(u).Component(), nil
		},
	)
}
