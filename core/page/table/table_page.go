package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	page2 "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/core/widget"
	networkTable "github.com/iridiumgo/iridium/network/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TablePageResolvable[T any] struct {
	page2.PanelPageResolvable
	Table table.TableResolvable[T]
}

func NewTablePageResolvable[T any](name string, slug string, table table.TableResolvable[T]) *TablePageResolvable[T] {
	tpr := &TablePageResolvable[T]{
		PanelPageResolvable: *page2.NewPanelPageResolvable(name, slug),
		Table:               table,
	}

	tpr.Carrier.PrefixedSubActionable("", table.Actionable)
	return tpr
}

func (fp *TablePageResolvable[T]) HeaderWidgets(widgets ...widget.IWidgetResolvable) *TablePageResolvable[T] {
	fp.HeaderWidgetsArr = widgets
	return fp
}

func (fp *TablePageResolvable[T]) HeaderActions(actions ...actions.IActionResolvable[*context.PanelPageContext]) *TablePageResolvable[T] {
	for _, a := range actions {
		a.ISetSlug(fp.Slug + "/action/" + a.GetSlug())
	}

	fp.HeaderActionsArr = actions
	return fp
}

// How we resolve actions & widgets should change. Take a look at how to do this using the bootstrapper instead
// of hardcoding it right into the page implementation. They should be decoupled since they are not related..

func (fp *TablePageResolvable[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []actions.IActionConcrete {
	var actions []actions.IActionConcrete
	for _, a := range fp.HeaderActionsArr {
		actions = append(actions, a.ResolveRaw(w, r))
	}
	return actions
}

func (fp *TablePageResolvable[T]) ResolveWidgets(w http.ResponseWriter, r *http.Request) []templ.Component {
	var widgets = make([]templ.Component, 0)
	for _, wid := range fp.HeaderWidgetsArr {
		widgets = append(widgets, wid.Component(w, r))
	}
	return widgets
}

func (fp *TablePageResolvable[T]) GetHeaderActions() []actions.IActionResolvable[*context.PanelPageContext] {
	return fp.HeaderActionsArr
}

func (fp *TablePageResolvable[T]) RegisterRoutes(mux wrapper.IMux) {
	// for _, a := range fp.HeaderActionsArr {
	// 	mux.HandleFunc(a.GetSlug(), a.HandleRegisterFunc)
	// }

	for _, w := range fp.HeaderWidgetsArr {
		w.RegisterRoutes(mux)
	}
	networkTable.RegisterRoutes[T](fp.Table, mux)
	mux.HandleFunc(
		fp.Slug, func(w http.ResponseWriter, r *http.Request) {
			comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*TablePageResolvable[T], *TablePageInstance[T], *context.PanelPageContext](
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
func (fp *TablePageResolvable[T]) Description(description string) *TablePageResolvable[T] {
	util.SetFieldValue(&fp.DescriptionStr, description)
	return fp
}

func (fp *TablePageResolvable[T]) Title(title string) *TablePageResolvable[T] {
	util.SetFieldValue(&fp.TitleStr, title)
	return fp
}

func (p *TablePageResolvable[T]) SubNavigable() *TablePageResolvable[T] {
	p.Navigable.NavGroupVisible = true
	return p
}

func (p *TablePageResolvable[T]) Icon(icon *icon.Icon) *TablePageResolvable[T] {
	p.Navigable.NavIcon = icon
	return p
}
