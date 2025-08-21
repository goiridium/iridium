package page

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/table"
	networkTable "github.com/asosick/iridium/network/core/table"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/layout/page"
	"net/http"
)

type TablePage[T any] struct {
	BasePanelPage
	Table   table.ResolvableTable[T]
	Actions []action.ResolvableAction[T]
	Driver  driver.Driver[T]
}

func (fp *TablePage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IConcreteAction {
	var actions []action.IConcreteAction
	for _, a := range fp.Actions {
		actions = append(actions, a.Resolve(w, r))
	}
	return actions
}

func (fp *TablePage[T]) ResolveWidgets(w http.ResponseWriter, r *http.Request) []templ.Component {
	var widgets = make([]templ.Component, 0)
	for _, wid := range fp.HeaderWidgets {
		widgets = append(widgets, wid.Component(w, r))
	}
	return widgets
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.Mux) {
	for _, a := range fp.Table.Actions {
		route := a.GetSlug()
		mux.HandleFunc(route, a.HandleRegisterFunc)
	}

	networkTable.RegisterRoutes[T](fp.Table, mux)
	mux.HandleFunc(fp.Slug, func(w http.ResponseWriter, r *http.Request) {
		config := page.CRUDPageWrapper{
			Title:          fp.Name,
			Description:    "My Description",
			HasBreadCrumbs: false,
			Actions:        nil,
			HeaderWidgets:  nil,
			FooterWidgets:  nil,
		}
		contentPage := page.NewCrudContentPage(config, networkTable.Component[T](fp.Table, w, r))
		err := contentPage.Component().Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Could not view page", 500)
			return
		}
	})
}
