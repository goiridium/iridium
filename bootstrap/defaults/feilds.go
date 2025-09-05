package defaults

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/layout/menu"
	viewComponents "github.com/asosick/iridium/view/components/fields"
	viewLayout "github.com/asosick/iridium/view/components/layout"
)

func fields() {
	bootstrap.RegisterNamedView[components.Button](
		views.Button, func(u components.Button) (templ.Component, error) {
			return viewComponents.NewButton(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteInput](
		views.Input, func(u components.ConcreteInput) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteSelect](
		views.Select, func(u components.ConcreteSelect) (templ.Component, error) {
			return nil, nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteRadio](
		views.Radio, func(u components.ConcreteRadio) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteDateTime](
		views.DateTimePicker, func(u components.ConcreteDateTime) (templ.Component, error) {
			return viewComponents.NewDateTimePicker(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteTextArea](
		views.TextArea, func(u components.ConcreteTextArea) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedResolver[menu.ResolvableMenu](
		resolvers.MenuResolver,
		func(w http.ResponseWriter, r *http.Request, v menu.ResolvableMenu) (bootstrap.Resolvable, error) {
			ctx := iridiumContext.NewActionContext(r, w)
			return v.Resolve(ctx), nil
		},
	)
	bootstrap.RegisterNamedView[menu.ConcreteMenu](
		views.LayoutMenu, func(u menu.ConcreteMenu) (templ.Component, error) {
			return viewLayout.Menu(), nil
		},
	)
}
