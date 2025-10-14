package panel

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon/icons"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	page2 "github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/widget"
)

func RegisterPanelPageResolvers[T any]() {

	bootstrap.RegisterContextFactory[*PanelPageResolvable, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *PanelPageResolvable) (*iridiumContext.PanelPageContext, error) {
			return iridiumContext.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve PanelPageResolvable -> PanelPageConcrete using a typed, context-aware resolver
	bootstrap.RegisterContextResolver[*PanelPageResolvable, *PanelPageConcrete, *iridiumContext.PanelPageContext](
		resolvers.BasePanelPageResolver,
		func(ctx *iridiumContext.PanelPageContext, v *PanelPageResolvable) (*PanelPageConcrete, error) {
			var actions = make([]actions.IActionConcrete, 0, len(v.HeaderActionsArr))
			for _, a := range v.HeaderActionsArr {
				actions = append(actions, a.ResolveRaw(ctx.Writer, ctx.Request))
			}

			var widgets = make([]widget.IWidgetConcrete, 0, len(v.HeaderWidgetsArr))
			for _, wid := range v.HeaderWidgetsArr {
				widgets = append(widgets, wid.ResolveViaRequest(ctx.Request, ctx.Writer))
			}

			return &PanelPageConcrete{
				BasePage:           page2.BasePage{},
				DescriptionStr:     "",
				HasBreadCrumbsBool: false,
				HeaderActionsArr:   actions,
				IconObj:            icons.Sheet,
				HeaderWidgetsArr:   widgets,
			}, nil
		},
	)
}
