package panel

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
)

type PanelPageResolvable struct {
	Carrier *traits.Actionable
	page.BasePage
	page.Navigable
	TitleStr           util.Resolvable[*iridiumContext.PanelPageContext, string]
	NavigationIcon     *icon.Icon
	SubPagesArr        []PanelPageResolvable
	DescriptionStr     util.Resolvable[*iridiumContext.PanelPageContext, string]
	HasBreadCrumbsBool util.Resolvable[*iridiumContext.PanelPageContext, bool]
	HeaderActionsArr   []actions.IActionResolvable[*iridiumContext.PanelPageContext]
	IconObj            util.Resolvable[*iridiumContext.PanelPageContext, *icon.Icon]
	HeaderWidgetsArr   []widget.IWidgetResolvable
}

func (ppr *PanelPageResolvable) Resolve(ctx *iridiumContext.PanelPageContext) *PanelPageConcrete {
	return &PanelPageConcrete{}
}

type PanelPageConcrete struct {
	page.BasePage
	page.Navigable
	TitleStr           string
	NavigationIcon     *icon.Icon
	SubPagesArr        []PanelPageConcrete
	DescriptionStr     string
	HasBreadCrumbsBool bool
	HeaderActionsArr   []actions.IActionConcrete
	IconObj            *icon.Icon
	HeaderWidgetsArr   []widget.IWidgetConcrete
}

type PanelPageInstance struct {
	PanelPageConcrete
	Content templ.Component
}
