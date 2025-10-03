package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	layout2 "github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	viewLayout "github.com/iridiumgo/iridium/view/components/layout"
)

func layoutViews() {
	bootstrap.RegisterNamedView[layout2.GridConcrete](
		views.Grid, func(u layout2.GridConcrete) (templ.Component, error) {
			return viewLayout.NewGrid(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[layout2.SectionConcrete](
		views.Section, func(u layout2.SectionConcrete) (templ.Component, error) {
			return viewLayout.NewSection(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[tabs.TabContainerConcrete](
		views.TabContainer, func(u tabs.TabContainerConcrete) (templ.Component, error) {
			return viewLayout.NewTabContainer(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[tabs.TabConcrete](
		views.Tab, func(u tabs.TabConcrete) (templ.Component, error) {
			return viewLayout.NewTab(u).Component(), nil
		},
	)
}
