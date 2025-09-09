package defaults

func pages() {
	// Build PanelPageContext from (w,r,v) when resolving a PanelPageResolvable
	// bootstrap.RegisterContextFactory[panel.PanelPageResolvable, *iridiumContext.PanelPageContext](
	// 	resolvers.BasePanelPageResolver,
	// 	func(w http.ResponseWriter, r *http.Request, _ panel.PanelPageResolvable) (*iridiumContext.PanelPageContext, error) {
	// 		return iridiumContext.NewPanelPageContext(r, w), nil
	// 	},
	// )
	//
	// // Resolve PanelPageResolvable -> PanelPageConcrete using a typed, context-aware resolver
	// bootstrap.RegisterContextResolver[panel.PanelPageResolvable, panel.PanelPageConcrete, *iridiumContext.PanelPageContext](
	// 	resolvers.BasePanelPageResolver,
	// 	func(ctx *iridiumContext.PanelPageContext, v panel.PanelPageResolvable) (panel.PanelPageConcrete, error) {
	// 		// Resolve header actions and widgets
	// 		var actions = make([]action.IActionConcrete, 0, len(v.HeaderActionsArr))
	// 		for _, a := range v.HeaderActionsArr {
	// 			actions = append(actions, a.Resolve(ctx.Writer, ctx.Request))
	// 		}
	// 		var widgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
	// 		// TOdo - update widget context to new methods
	// 		wctx := iridiumContext.NewWidgetContext(ctx.Request, ctx.Writer)
	// 		for _, wid := range v.HeaderWidgetsArr {
	// 			widgets = append(widgets, wid.Resolve(wctx))
	// 		}
	//
	// 		return panel.PanelPageConcrete{
	// 			BasePage:           page2.BasePage{},
	// 			DescriptionStr:     "",
	// 			HasBreadCrumbsBool: false,
	// 			HeaderActionsArr:   actions,
	// 			IconObj:            icons.Sheet,
	// 			HeaderWidgetsArr:   widgets,
	// 		}, nil
	// 	},
	// )

	// Views for page wrappers

}
