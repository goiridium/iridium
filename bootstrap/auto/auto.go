package auto

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/defaults"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/field/layout"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/layout/menu"
	"github.com/asosick/iridium/core/layout/navigation"
	page2 "github.com/asosick/iridium/core/page"
	form2 "github.com/asosick/iridium/core/page/form"
	table2 "github.com/asosick/iridium/core/page/table"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/core/widget/chart"
	"github.com/asosick/iridium/core/widget/stats"
	viewComponents "github.com/asosick/iridium/view/components/fields"
	viewLayout "github.com/asosick/iridium/view/components/layout"
	tableView "github.com/asosick/iridium/view/components/table"
	viewForm "github.com/asosick/iridium/view/layout/form"
	viewNav "github.com/asosick/iridium/view/layout/navigation"
	"github.com/asosick/iridium/view/layout/page"
	"github.com/asosick/iridium/view/pages"
	viewWidgets "github.com/asosick/iridium/view/widgets"
)

func init() {
	// Forms
	bootstrap.RegisterNamedView(
		views.FormViewBase, func(v form.FormInstance) (templ.Component, error) {
			concreteForm := viewForm.NewConcreteForm(v)
			return concreteForm.Component(), nil
		},
	)

	// FieldsArr
	bootstrap.RegisterNamedView[components.Button](
		views.Button, func(u components.Button) (templ.Component, error) {
			return viewComponents.NewButton(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteInput](
		views.Input, func(u components.ConcreteInput) (templ.Component, error) {
			return viewComponents.NewInput(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteSelect](
		views.Select, func(u components.ConcreteSelect) (templ.Component, error) {
			return nil, nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteRadio](
		views.Radio, func(u components.ConcreteRadio) (templ.Component, error) {
			return viewComponents.NewRadio(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteDateTime](
		views.DateTimePicker, func(u components.ConcreteDateTime) (templ.Component, error) {
			return viewComponents.NewDateTimePicker(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[components.ConcreteTextArea](
		views.TextArea, func(u components.ConcreteTextArea) (templ.Component, error) {
			return viewComponents.NewTextArea(u).Component(), nil
		},
	)

	// Navigation
	bootstrap.RegisterNamedView[navigation.NavBar](
		views.NavBar, func(u navigation.NavBar) (templ.Component, error) {
			return viewNav.NavBar(&u), nil
		},
	)

	bootstrap.RegisterNamedView[navigation.NavLinkGroup](
		views.NavLinkGroup, func(u navigation.NavLinkGroup) (templ.Component, error) {
			return viewNav.NavLinkGroup(u), nil
		},
	)
	bootstrap.RegisterNamedView[navigation.NavLink](
		views.NavLink, func(u navigation.NavLink) (templ.Component, error) {
			return viewNav.NavLink(u), nil
		},
	)
	bootstrap.RegisterStaticView(views.NavHeader, viewNav.NavigationHeader())
	bootstrap.RegisterStaticView(views.NavSideBarFooter, viewNav.NavSideBarFooter())
	bootstrap.RegisterStaticView(views.NavTopBarFooter, viewNav.NavTopBarFooter())

	// Layout
	bootstrap.RegisterNamedView[layout.ConcreteGrid](
		views.Grid, func(u layout.ConcreteGrid) (templ.Component, error) {
			return viewLayout.NewGrid(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[layout.ConcreteSection](
		views.Section, func(u layout.ConcreteSection) (templ.Component, error) {
			return viewLayout.NewSection(u).Component(), nil
		},
	)

	// Widgets
	bootstrap.RegisterNamedResolver[chart.ResolvableChartWidget](
		resolvers.ChartWidgetResolver,
		func(w http.ResponseWriter, r *http.Request, v chart.ResolvableChartWidget) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := iridiumContext.NewWidgetContext(r, w)
					comp := v.Resolve(ctx)
					return comp, nil
				},
			), nil
		},
	)
	bootstrap.RegisterNamedView[chart.ConcreteChartWidget](
		views.ChartWidget, func(u chart.ConcreteChartWidget) (templ.Component, error) {
			return viewWidgets.NewChartWidget(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[stats.ConcreteStatWidget](
		views.StatWidget, func(u stats.ConcreteStatWidget) (templ.Component, error) {
			return viewWidgets.NewStatWidgets(u).Component(), nil
		},
	)

	// ActionsArr
	// defaults.RegisterActionResolvers()
	defaults.RegisterActionViews()

	// #######//
	// Pages //
	// #######//
	// Pages
	bootstrap.RegisterNamedResolver[page2.ResolvablePanelPage](
		resolvers.BasePanelPageResolver,
		func(w http.ResponseWriter, r *http.Request, v page2.ResolvablePanelPage) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					// TODO - update how actions are handled along with widgets
					var actions = make([]action.IConcreteAction, 0)
					for _, a := range v.HeaderActionsArr {
						actions = append(actions, a.Resolve(w, r))
					}
					var widgets = make([]widget.IConcreteWidget, 0)
					ctx := iridiumContext.NewWidgetContext(r, w)
					for _, wid := range v.HeaderWidgetsArr {
						widgets = append(widgets, wid.Resolve(ctx))
					}

					return page2.ConcretePanelPage{
						BasePage:           page2.BasePage{},
						DescriptionStr:     "",
						HasBreadCrumbsBool: false,
						HeaderActionsArr:   actions,
						IconObj:            icons.Sheet,
						HeaderWidgetsArr:   widgets,
					}, nil
				},
			), nil
		},
	)

	bootstrap.RegisterNamedView[page.CrudContentPage](
		views.PagePanelForm, func(u page.CrudContentPage) (templ.Component, error) {
			return u.Component(), nil
		},
	)
	bootstrap.RegisterNamedView[table2.TablePageInstance](
		views.PagePanelTable, func(u table2.TablePageInstance) (templ.Component, error) {
			contentPage := page.CrudContentPage{
				CRUDPageWrapper: page.CRUDPageWrapper{
					ConcretePanelPage: page2.ConcretePanelPage{
						BasePage: page2.BasePage{
							Name: u.Name,
						},
						TitleStr:           u.TitleStr,
						HasBreadCrumbsBool: u.HasBreadCrumbsBool,
						IconObj:            u.IconObj,
						DescriptionStr:     u.DescriptionStr,
						HeaderActionsArr:   u.HeaderActionsArr,
						HeaderWidgetsArr:   u.HeaderWidgetsArr,
					},
				},
				Content: util.UnwrapComponent(
					bootstrap.ResolveTypedView[table.InstanceTable](
						views.TableViewBase, u.Table,
					),
				),
			}
			return contentPage.Component(), nil
		},
	)
	bootstrap.RegisterNamedView[form2.FormPageInstance](
		views.PagePanelForm, func(u form2.FormPageInstance) (templ.Component, error) {
			contentPage := page.CrudContentPage{
				CRUDPageWrapper: page.CRUDPageWrapper{
					ConcretePanelPage: page2.ConcretePanelPage{
						BasePage: page2.BasePage{
							Name: u.Name,
						},
						TitleStr:           u.TitleStr,
						HasBreadCrumbsBool: u.HasBreadCrumbsBool,
						IconObj:            u.IconObj,
						DescriptionStr:     u.DescriptionStr,
						HeaderActionsArr:   u.HeaderActionsArr,
						HeaderWidgetsArr:   u.HeaderWidgetsArr,
					},
				},
				Content: util.UnwrapComponent(
					bootstrap.ResolveTypedView[form.FormInstance](
						views.FormViewBase, u.Form,
					),
				),
			}
			return contentPage.Component(), nil
		},
	)

	// Error Pages
	bootstrap.RegisterNamedView[pages.ErrorPageData](
		views.ErrorView, func(u pages.ErrorPageData) (templ.Component, error) {
			return pages.ErrorPage(u), nil
		},
	)
	bootstrap.RegisterStaticView(views.ErrorNotFoundView, pages.NotFoundPage())
	bootstrap.RegisterStaticView(views.ErrorInternalServerErrorView, pages.InternalServerErrorPage())
	bootstrap.RegisterStaticView(views.ErrorForbiddenPageView, pages.ForbiddenPage())
	bootstrap.RegisterStaticView(views.ErrorUnauthorizedView, pages.UnauthorizedPage())
	bootstrap.RegisterStaticView(views.ErrorBadRequestView, pages.BadRequestPage())
	bootstrap.RegisterStaticView(views.ErrorServiceUnavailableView, pages.ServiceUnavailablePage())

	// Table
	bootstrap.RegisterNamedView(
		views.TableViewBase, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).Component(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewData, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).TableContent(), nil
		},
	)
	bootstrap.RegisterNamedView(
		views.TableViewRow, func(v table.InstanceTable) (templ.Component, error) {
			return tableView.NewBaseTable(v).TableRow(), nil
		},
	)

	// Menu
	bootstrap.RegisterNamedResolver[menu.ResolvableMenu](
		resolvers.MenuResolver,
		func(w http.ResponseWriter, r *http.Request, v menu.ResolvableMenu) (bootstrap.Resolvable, error) {
			ctx := iridiumContext.NewActionContext(r, w)
			return v.Resolve(ctx), nil
		},
	)
	bootstrap.RegisterNamedView[menu.ConcreteMenu](
		views.LayoutMenu, func(u menu.ConcreteMenu) (templ.Component, error) {
			return viewLayout.Menu(), nil
		},
	)
}
