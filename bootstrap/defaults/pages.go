package defaults

import (
	"net/http"

	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/widget"
)

func pages() {
	// Build PanelPageContext from (w,r,v) when resolving a PanelPageResolvable
	bootstrap.RegisterContextFactory[page2.PanelPageResolvable, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ page2.PanelPageResolvable) (*iridiumContext.PanelPageContext, error) {
			return iridiumContext.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve PanelPageResolvable -> PanelPageConcrete using a typed, context-aware resolver
	bootstrap.RegisterContextResolver[page2.PanelPageResolvable, page2.PanelPageConcrete, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(ctx *iridiumContext.PanelPageContext, v page2.PanelPageResolvable) (page2.PanelPageConcrete, error) {
			// Resolve header actions and widgets
			var actions = make([]action.IActionConcrete, 0, len(v.HeaderActionsArr))
			for _, a := range v.HeaderActionsArr {
				actions = append(actions, a.Resolve(ctx.Writer, ctx.Request))
			}
			var widgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
			// TOdo - update widget context to new methods
			wctx := iridiumContext.NewWidgetContext(ctx.Request, ctx.Writer)
			for _, wid := range v.HeaderWidgetsArr {
				widgets = append(widgets, wid.Resolve(wctx))
			}

			return page2.PanelPageConcrete{
				BasePage:           page2.BasePage{},
				DescriptionStr:     "",
				HasBreadCrumbsBool: false,
				HeaderActionsArr:   actions,
				IconObj:            icons.Sheet,
				HeaderWidgetsArr:   widgets,
			}, nil
		},
	)

	// Views for page wrappers

}
