package panel

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	"github.com/iridiumgo/iridium/core/page/new/form"
)

func RegisterPageResolvers[T any]() {
	// Base Form Page Context
	bootstrap.RegisterContextFactory[*PanelFormPage[T], *context.PanelPageContext](
		resolvers.FormPageResolverNew,
		func(w http.ResponseWriter, r *http.Request, _ *PanelFormPage[T]) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Panel Page Context
	bootstrap.RegisterContextFactory[*PanelPageResolvable, *context.PanelPageContext](
		resolvers.FormPanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *PanelPageResolvable) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Form Pages
	bootstrap.RegisterContextResolver[*form.FormPage[T], *new2.BasePageInstance, *context.PanelPageContext](
		resolvers.FormPageResolverNew, func(ctx *context.PanelPageContext, v *form.FormPage[T]) (*new2.BasePageInstance, error) {
			formComponent, _ := v.Form.ResolveComponentRaw(ctx.Writer, ctx.Request)

			return &new2.BasePageInstance{
				Name:    v.Name,
				Slug:    v.Slug,
				Content: formComponent,
			}, nil
		},
	)

	// Panel Form Page

	bootstrap.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
		resolvers.FormPanelPageResolver, func(ctx *context.PanelPageContext, v *PanelFormPage[T]) (*PanelPageInstance, error) {
			return &PanelPageInstance{
				PanelPageConcrete: *v.panelPage.Resolve(ctx),
				BasePageInstance:  *v.formPage.Resolve(ctx),
			}, nil
		},
	)
}
