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
	bootstrap.RegisterContextResolver[*components.ButtonResolvable[*iridiumContext.ActionContext], *components.ButtonConcrete, *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(ctx *iridiumContext.ActionContext, v *components.ButtonResolvable[*iridiumContext.ActionContext]) (*components.ButtonConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*components.ButtonResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.ButtonResolver,
		func(w http.ResponseWriter, r *http.Request, _ *components.ButtonResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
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

	bootstrap.RegisterContextResolver[*menu.MenuResolvable[*iridiumContext.ActionContext], *menu.MenuConcrete, *iridiumContext.ActionContext](
		resolvers.MenuResolver,
		func(ctx *iridiumContext.ActionContext, v *menu.MenuResolvable[*iridiumContext.ActionContext]) (*menu.MenuConcrete, error) {
			return v.ResolveToConcrete(ctx), nil
		},
	)
	bootstrap.RegisterContextFactory[*menu.MenuResolvable[*iridiumContext.ActionContext], *iridiumContext.ActionContext](
		resolvers.MenuResolver,
		func(w http.ResponseWriter, r *http.Request, _ *menu.MenuResolvable[*iridiumContext.ActionContext]) (*iridiumContext.ActionContext, error) {
			return iridiumContext.NewActionContext(r, w), nil
		},
	)

	bootstrap.RegisterNamedView[menu.MenuConcrete](
		views.LayoutMenu, func(u menu.MenuConcrete) (templ.Component, error) {
			return viewLayout.NewMenu(u).Component(), nil
		},
	)
}
