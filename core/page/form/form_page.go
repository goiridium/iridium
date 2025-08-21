package form

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/form"
	page2 "github.com/asosick/iridium/core/page"
	networkForm "github.com/asosick/iridium/network/core/form"
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/layout/page"
	"net/http"
)

type FormPage[T any] struct {
	page2.BasePanelPage
	Form    form.ConcreteForm[T]
	Actions []action.ResolvableAction[T]
	Driver  driver.Driver[T]
}

func (fp *FormPage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IConcreteAction {
	var actions []action.IConcreteAction
	for _, a := range fp.Actions {
		actions = append(actions, a.Resolve(w, r))
	}
	return actions
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.Mux) {
	networkForm.RegisterRoutes[T](&fp.Form, mux)
	mux.HandleFunc(fp.Slug, func(writer http.ResponseWriter, request *http.Request) {
		config := page.CRUDPageWrapper{
			Title:          fp.Name,
			Description:    "My Description",
			HasBreadCrumbs: false,
			Actions:        nil,
			HeaderWidgets:  nil,
			FooterWidgets:  nil,
		}
		contentPage := page.NewCrudContentPage(config, networkForm.Component[T](&fp.Form, writer, request))
		err := contentPage.Component().Render(request.Context(), writer)
		if err != nil {
			http.Error(writer, "Could not view page", 500)
			return
		}
	})
}
