package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	layout2 "github.com/asosick/iridium/core/field/layout"
	viewLayout "github.com/asosick/iridium/view/components/layout"
)

func layout() {
	bootstrap.RegisterNamedView[layout2.ConcreteGrid](
		views.Grid, func(u layout2.ConcreteGrid) (templ.Component, error) {
			return viewLayout.NewGrid(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[layout2.ConcreteSection](
		views.Section, func(u layout2.ConcreteSection) (templ.Component, error) {
			return viewLayout.NewSection(u).Component(), nil
		},
	)
}
