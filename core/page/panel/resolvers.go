package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterPageResolvers[T core.Model]() {
	// Panel Form Record page
	{
		bootstrap.RegisterContextFactory[*PanelFormRecordPage[T], *ctxPanel.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormRecordPage[T]) (*ctxPanel.PanelPageRecordContext[T], error) {
				model, _, err := driver.GetModelFromRequest[T](r, v.Driver)
				if err != nil {
					return nil, err
				}
				return &ctxPanel.PanelPageRecordContext[T]{
					PanelPage: &ctxPanel.PanelPage{
						Context: context.NewContext(r, w),
					},
					Model: model,
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormRecordPage[T], *PanelPageInstance, *ctxPanel.PanelPageRecordContext[T]](
			resolvers.RecordFormPanelPageResolver, func(ctx *ctxPanel.PanelPageRecordContext[T], v *PanelFormRecordPage[T]) (*PanelPageInstance, error) {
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
		bootstrap.RegisterContextFactory[*PanelFormPage[T], *ctxPanel.PanelPage](
			resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelFormPage[T]) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelFormPage[T], *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.FormPanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelFormPage[T]) (*PanelPageInstance, error) {
				formConcrete, _ := v.FormPage.Form.ResolveConcreteRaw(ctx.GetWriter(), ctx.GetRequest())

				var comp templ.Component
				var err error
				if v.viewResolverFn != nil {
					comp, err = v.viewResolverFn(ctx.Writer, ctx.Request, formConcrete)
					if err != nil {
						return nil, err
					}
				} else {
					comp = formConcrete.Component()
				}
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
		bootstrap.RegisterContextFactory[*CustomPanelPage, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *CustomPanelPage) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*CustomPanelPage, *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.CustomPanelPageResolver, func(ctx *ctxPanel.PanelPage, v *CustomPanelPage) (*PanelPageInstance, error) {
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
		bootstrap.RegisterContextFactory[*PanelTablePage[T], *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *PanelTablePage[T]) (*ctxPanel.PanelPage, error) {
				return &ctxPanel.PanelPage{
					Context: context.NewContext(r, w),
				}, nil
			},
		)

		bootstrap.RegisterContextResolver[*PanelTablePage[T], *PanelPageInstance, *ctxPanel.PanelPage](
			resolvers.TablePanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelTablePage[T]) (*PanelPageInstance, error) {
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
		bootstrap.RegisterContextResolver[*PanelPageResolvable[*ctxPanel.PanelPage, T], *PanelPageConcrete, *ctxPanel.PanelPage](
			resolvers.BasePanelPageResolver, func(ctx *ctxPanel.PanelPage, v *PanelPageResolvable[*ctxPanel.PanelPage, T]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*ctxPanel.PanelPage, T](ctx, v)
			},
		)

		bootstrap.RegisterContextResolver[*PanelPageResolvable[*ctxPanel.PanelPageRecordContext[T], T], *PanelPageConcrete, *ctxPanel.PanelPageRecordContext[T]](
			resolvers.BasePanelPageResolver, func(ctx *ctxPanel.PanelPageRecordContext[T], v *PanelPageResolvable[*ctxPanel.PanelPageRecordContext[T], T]) (*PanelPageConcrete, error) {
				return resolveBasePanelPage[*ctxPanel.PanelPageRecordContext[T], T](ctx, v)
			},
		)
	}

}

func resolveBasePanelPage[Context context.CustomContext, T core.Model](ctx Context, v *PanelPageResolvable[Context, T]) (*PanelPageConcrete, error) {
	var headerActions = make([]actions.IActionConcrete, 0, len(v.HeaderActionsArr))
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
		PanelNavElement: v.PanelNavElement,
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
