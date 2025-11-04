package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/page"
)

func RegisterPageResolvers[T any]() {

	// Panel Form Record page
	{
		bootstrap.RegisterContextFactory[*PanelFormRecordPage[T], *context.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormRecordPage[T]) (*context.PanelPageRecordContext[T], error) {
				model, err := driver.GetModelFromRequest[T](r, v.Driver)
				if err != nil {
					return nil, err
				}
				return &context.PanelPageRecordContext[T]{
					PanelPageContext: &context.PanelPageContext{
						Context: context.NewContext(r, w),
					},
					Model: model,
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormRecordPage[T], templ.Component, *context.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(ctx *context.PanelPageRecordContext[T], v *PanelFormRecordPage[T]) (templ.Component, error) {
				formPageContent, _ := v.FormPage.GetComponent(ctx.GetWriter(), ctx.GetRequest())

				panelPageConcrete := *v.PanelPageResolvable.Resolve(ctx)
				return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: page.BasePageInstance{
						Name:    v.Name,
						Slug:    v.Slug,
						Content: formPageContent,
					},
				}), nil
			},
		)
	}

	// Panel Form Page
	{
		bootstrap.RegisterContextFactory[*PanelPageResolvable[*context.PanelPageContext], *context.PanelPageContext](
			resolvers.BasePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelPageResolvable[*context.PanelPageContext]) (*context.PanelPageContext, error) {
				return &context.PanelPageContext{
					Context: context.NewContext(r, w),
				}, nil
			},
		)
	}

	// Panel Form Page

	//bootstrap.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
	//	resolvers.FormPanelPageResolver, func(ctx *context.PanelPageContext, v *PanelFormPage[T]) (*PanelPageInstance, error) {
	//		return &PanelPageInstance{
	//			PanelPageConcrete: *v.panelPage.Resolve(ctx),
	//			BasePageInstance:  *v.formPage.Resolve(ctx),
	//		}, nil
	//	},
	//)
}
