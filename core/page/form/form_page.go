package form

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/form"
	page2 "github.com/asosick/iridium/core/page"
	networkForm "github.com/asosick/iridium/network/core/form"
	"github.com/asosick/iridium/network/wrapper"
	"net/http"
)

type FormPage[T any] struct {
	page2.ResolvablePanelPage
	Form form.ConcreteForm[T]
}

//// TODO - These actions should be resolved a different way. Via bootstrap probably!
//func (fp *FormPage[T]) ResolveActions(w http.ResponseWriter, r *http.Request) []action.IConcreteAction {
//	var actions []action.IConcreteAction
//	for _, a := range fp.Actions {
//		actions = append(actions, a.Resolve(w, r))
//	}
//	return actions
//}

//func (fp *FormPage[T]) Resolve(ctx iridiumContext.Context) []templ.Component {
//
//}

func (fp *FormPage[T]) GetHeaderActions() []action.IResolvableAction {
	return fp.HeaderActions
}

func (fp *FormPage[T]) RegisterRoutes(mux wrapper.Mux) {
	networkForm.RegisterRoutes[T](&fp.Form, mux)
	mux.HandleFunc(fp.Slug, func(w http.ResponseWriter, r *http.Request) {
		comp, err := bootstrap.ResolveToComponent(w, r, bootstrap.FormPageResolver, bootstrap.PagePanelForm, fp)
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
