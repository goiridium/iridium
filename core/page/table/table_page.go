package table

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/action"
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget"
	networkTable "github.com/asosick/iridium/network/core/table"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type TablePage[T any] struct {
	page2.ResolvablePanelPage
	Table table.ResolvableTable[T]
}

func (fp *TablePage[T]) SetHeaderWidgets(widgets ...widget.IResolvableWidget) *TablePage[T] {
	fp.HeaderWidgets = widgets
	return fp
}

func (fp *TablePage[T]) SetHeaderActions(actions ...action.IResolvableAction) *TablePage[T] {
	for _, a := range actions {
		a.ISetSlug(fp.Slug + "/action/" + a.GetSlug())
	}

	fp.HeaderActions = actions
	return fp
}

// How we resolve actions & widgets should change. Take a look at how to do this using the bootstrapper instead
// of hardcoding it right into the page implementation. They should be decoupled since they are not related..

func (fp *TablePage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IConcreteAction {
	var actions []action.IConcreteAction
	for _, a := range fp.HeaderActions {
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

func (fp *TablePage[T]) GetHeaderActions() []action.IResolvableAction {
	return fp.HeaderActions
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.Mux) {
	for _, a := range fp.HeaderActions {
		mux.HandleFunc(a.GetSlug(), a.HandleRegisterFunc)
	}

	for _, w := range fp.HeaderWidgets {
		w.RegisterRoutes(mux)
	}
	networkTable.RegisterRoutes[T](fp.Table, mux)
	mux.HandleFunc(fp.Slug, func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.TablePageResolver, bootstrap.PagePanelTable, fp)
		if err != nil {
			http.Error(w, "Could not view page", 500)
			return
		}
		err = comp.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Could not view page", 500)
			return
		}
	})
}
