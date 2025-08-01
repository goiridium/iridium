package page

import (
	"iridium/core/action"
	"iridium/core/driver"
	"iridium/core/form"
	"iridium/view/page"
	"net/http"
)

type FormPage[T any] struct {
	BasePage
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

func (fp *FormPage[T]) RegisterRoutes(mux *http.ServeMux) {
	fp.Form.RegisterRoutes(mux)
	mux.HandleFunc(fp.Slug, func(writer http.ResponseWriter, request *http.Request) {
		err := page.CrudContentPage[T](fp.Name, "", fp.ResolveActions(writer, request), fp.Form.Component()).Render(request.Context(), writer)
		if err != nil {
			http.Error(writer, "Could not view page", 500)
			return
		}
	})
}
