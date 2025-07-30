package page

import (
	"iridium/core/action"
	"iridium/core/driver"
	"iridium/core/form"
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
