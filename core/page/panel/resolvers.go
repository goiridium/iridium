package panel

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterPageResolvers[T core.Model]() {
	// Panel Form Record page
	{
		bootstrap.RegisterContextFactory[*PanelFormRecordPage[T], *context.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormRecordPage[T]) (*context.PanelPageRecordContext[T], error) {
				model, _, err := driver.GetModelFromRequest[T](r, v.Driver)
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

		bootstrap.RegisterContextResolver[*PanelFormRecordPage[T], *PanelPageInstance, *context.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(ctx *context.PanelPageRecordContext[T], v *PanelFormRecordPage[T]) (*PanelPageInstance, error) {
				formPageContent, _ := v.FormPage.Form.ResolveComponentRaw(ctx.GetWriter(), ctx.GetRequest())

				panelPageConcrete := v.PanelPageResolvable.Resolve(ctx)
				return &PanelPageInstance{
					PanelPageConcrete: panelPageConcrete,
					BasePageInstance: &page.BasePageInstance{
						Name:    v.NameStr,
						Slug:    v.SlugStr,
						Content: formPageContent,
					},
				}, nil
			},
		)
	}

	// Panel Form Page
	{
		bootstrap.RegisterContextFactory[*PanelFormPage[T], *context.PanelPageContext](
			resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormPage[T]) (*context.PanelPageContext, error) {
				return &context.PanelPageContext{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
			resolvers.FormPanelPageResolver, func(ctx *context.PanelPageContext, v *PanelFormPage[T]) (*PanelPageInstance, error) {
				comp, _ := v.FormPage.Form.ResolveComponentRaw(ctx.GetWriter(), ctx.GetRequest())
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:    v.NameStr,
						Slug:    v.SlugStr,
						Content: comp,
					},
				}, nil
			},
		)
	}

	// Custom Panel Page
	{
		bootstrap.RegisterContextFactory[*CustomPanelPage, *context.PanelPageContext](
			resolvers.CustomPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *CustomPanelPage) (*context.PanelPageContext, error) {
				return &context.PanelPageContext{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*CustomPanelPage, *PanelPageInstance, *context.PanelPageContext](
			resolvers.CustomPanelPageResolver, func(ctx *context.PanelPageContext, v *CustomPanelPage) (*PanelPageInstance, error) {
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:    v.NameStr,
						Slug:    v.SlugStr,
						Content: v.Content,
					},
				}, nil
			},
		)
	}

	// Table Panel Page
	{
		bootstrap.RegisterContextFactory[*PanelTablePage[T], *context.PanelPageContext](
			resolvers.TablePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelTablePage[T]) (*context.PanelPageContext, error) {
				return &context.PanelPageContext{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelTablePage[T], *PanelPageInstance, *context.PanelPageContext](
			resolvers.TablePanelPageResolver, func(ctx *context.PanelPageContext, v *PanelTablePage[T]) (*PanelPageInstance, error) {
				formPageContent := v.TablePage.TableResolvable.ResolveRaw(ctx.GetWriter(), ctx.GetRequest())
				return &PanelPageInstance{
					PanelPageConcrete: v.PanelPageResolvable.Resolve(ctx),
					BasePageInstance: &page.BasePageInstance{
						Name:    v.TablePage.NameStr,
						Slug:    v.TablePage.BasePage.SlugStr,
						Content: formPageContent,
					},
				}, nil
			},
		)
	}

	// Panel Page Resolvers
	{
		bootstrap.RegisterContextResolver[*PanelPageResolvable[*context.PanelPageContext], *PanelPageConcrete, *context.PanelPageContext](
			resolvers.BasePanelPageResolver, func(ctx *context.PanelPageContext, v *PanelPageResolvable[*context.PanelPageContext]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*context.PanelPageContext](ctx, v)
			},
		)

		bootstrap.RegisterContextResolver[*PanelPageResolvable[*context.PanelPageRecordContext[T]], *PanelPageConcrete, *context.PanelPageRecordContext[T]](
			resolvers.BasePanelPageResolver, func(ctx *context.PanelPageRecordContext[T], v *PanelPageResolvable[*context.PanelPageRecordContext[T]]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*context.PanelPageRecordContext[T]](ctx, v)
			},
		)
	}

	// Page Action Resolvers
	{
		actions.RegisterActionResolver[*context.PanelPageContext]()
		actions.RegisterActionResolver[*context.PanelPageRecordContext[T]]()

		bootstrap.RegisterActionContextFactoryAllRoutes[*actions.ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T]], *context.PanelPageRecordContext[T]](
			func(w http.ResponseWriter, r *http.Request, v *actions.ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T]]) (*context.PanelPageRecordContext[T], error) {
				//model, _, err := driver.GetModelFromRequest[T](r, v.ModelDriver)
				//model := nil
				//if err != nil {
				//	return nil, err
				//}
				// TODO - handle model call back and drivers properly. Probably need two strucsts. One for action & one for action with record
				return &context.PanelPageRecordContext[T]{
					PanelPageContext: context.NewPanelPageContext(r, w),
					Model:            nil,
				}, nil
			},
		)
	}
}

func resolveBasePanelPage[Context context.CustomContext](ctx Context, v *PanelPageResolvable[Context]) (*PanelPageConcrete, error) {
	var headerActions = make([]*actions.ActionConcrete, 0, len(v.HeaderActionsArr))
	for _, a := range v.HeaderActionsArr {
		headerActions = append(headerActions, a.Resolve(ctx))
	}

	var widgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
	for _, wid := range v.HeaderWidgetsArr {
		widgets = append(widgets, wid.ResolveViaRequest(ctx.GetRequest(), ctx.GetWriter()))
	}

	//var subPages = make([]PanelPageConcrete, 0, len(ppr.SubPagesArr))
	//for _, sp := range ppr.SubPagesArr {
	//	subPages = append(subPages, *sp.Resolve(ctx))
	//}

	return &PanelPageConcrete{
		Navigable: v.Navigable,
		//Carrier: ppr.Carrier,
		TitleStr: v.TitleStr.Get(ctx),
		//SubPagesArr:        subPages,
		DescriptionStr:     v.DescriptionStr.Get(ctx),
		HasBreadCrumbsBool: v.HasBreadCrumbsBool.Get(ctx),
		HeaderActionsArr:   headerActions,
		HeaderWidgetsArr:   widgets,
		ContentSizeEnum:    v.ContentSizeEnum.Get(ctx),
	}, nil
}
