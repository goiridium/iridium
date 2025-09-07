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
	bootstrap.RegisterNamedResolver[components.ButtonResolvable[*iridiumContext.ActionContext]](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, v components.ButtonResolvable[*iridiumContext.ActionContext]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := iridiumContext.NewActionContext(r, w)
					return v.ResolveToConcrete(ctx), nil

				},
			), nil
		},
	)
	bootstrap.RegisterNamedView[components.ButtonConcrete](
		views.Button, func(u components.ButtonConcrete) (templ.Component, error) {
			return viewComponents.NewButton(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.InputConcrete](
		views.Input, func(u components.InputConcrete) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.SelectConcrete](
		views.Select, func(u components.SelectConcrete) (templ.Component, error) {
			return nil, nil
		},
	)
	bootstrap.RegisterNamedView[components.RadioConcrete](
		views.Radio, func(u components.RadioConcrete) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.DateTimeConcrete](
		views.DateTimePicker, func(u components.DateTimeConcrete) (templ.Component, error) {
			return viewComponents.NewDateTimePicker(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.TextAreaConcrete](
		views.TextArea, func(u components.TextAreaConcrete) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedResolver[menu.MenuResolvable[*iridiumContext.ActionContext]](
		resolvers.MenuResolver,
		func(w http.ResponseWriter, r *http.Request, v menu.MenuResolvable[*iridiumContext.ActionContext]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {

					ctx := iridiumContext.NewActionContext(r, w)
					return v.ResolveToConcrete(ctx), nil
				},
			), nil
		},
	)
	bootstrap.RegisterNamedView[menu.MenuConcrete](
		views.LayoutMenu, func(u menu.MenuConcrete) (templ.Component, error) {
			return viewLayout.NewMenu(u).Component(), nil
		},
	)
}
