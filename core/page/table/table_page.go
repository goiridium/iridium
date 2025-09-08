package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/core/widget"
	networkTable "github.com/asosick/iridium/network/core/table"
	"github.com/asosick/iridium/network/wrapper"
)

type TablePage[T any] struct {
	page2.PanelPageResolvable
	Table table.TableResolvable[T]
}

func (fp *TablePage[T]) HeaderWidgets(widgets ...widget.IWidgetResolvable) *TablePage[T] {
	fp.HeaderWidgetsArr = widgets
	return fp
}

func (fp *TablePage[T]) HeaderActions(actions ...action.IResolvableAction) *TablePage[T] {
	for _, a := range actions {
		a.ISetSlug(fp.Slug + "/action/" + a.GetSlug())
	}

	fp.HeaderActionsArr = actions
	return fp
}

// How we resolve actions & widgets should change. Take a look at how to do this using the bootstrapper instead
// of hardcoding it right into the page implementation. They should be decoupled since they are not related..

func (fp *TablePage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IActionConcrete {
	var actions []action.IActionConcrete
	for _, a := range fp.HeaderActionsArr {
		actions = append(actions, a.Resolve(w, r))
	}
	return actions
}

func (fp *TablePage[T]) ResolveWidgets(w http.ResponseWriter, r *http.Request) []templ.Component {
	var widgets = make([]templ.Component, 0)
	for _, wid := range fp.HeaderWidgetsArr {
		widgets = append(widgets, wid.Component(w, r))
	}
	return widgets
}

func (fp *TablePage[T]) GetHeaderActions() []action.IResolvableAction {
	return fp.HeaderActionsArr
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	for _, a := range fp.HeaderActionsArr {
		mux.HandleFunc(a.GetSlug(), a.HandleRegisterFunc)
	}

	for _, w := range fp.HeaderWidgetsArr {
		w.RegisterRoutes(mux)
	}
	networkTable.RegisterRoutes[T](fp.Table, mux)
	mux.HandleFunc(
		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TablePage[T], *TablePageInstance, *context.PanelPageContext](
				w, r, resolvers.TablePageResolver, views.PagePanelTable, fp,
			)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, err.Error(), 500)
				return
			}
			err = comp.Render(r.Context(), w)
			if err != nil {
				logger.Assert(err.Error())
				http.Error(w, err.Error(), 500)
				return
			}
		},
	)
}

// Setters
func (fp *TablePage[T]) Description(description string) *TablePage[T] {
	util.SetFieldValue(&fp.DescriptionStr, description)
	return fp
}

func (fp *TablePage[T]) Title(title string) *TablePage[T] {
	util.SetFieldValue(&fp.TitleStr, title)
	return fp
}

func (p *TablePage[T]) SubNavigable() *TablePage[T] {
	p.Navigable.NavGroupVisible = true
	return p
}

func (p *TablePage[T]) Icon(icon *icon.Icon) *TablePage[T] {
	p.Navigable.NavIcon = icon
	return p
}
