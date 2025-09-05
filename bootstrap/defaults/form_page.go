package defaults

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	coreForm "github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page/form"

	"net/http"
)

func RegisterFormPageResolver[T any]() {
	bootstrap.RegisterNamedResolver[form.FormPage[T]](
		resolvers.FormPageResolver,
		func(w http.ResponseWriter, r *http.Request, v form.FormPage[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					// _ = v.ResolveActions(w, r)
					panelPageCtx := context.NewPanelPageContext(r, w)

					formInstance, err := bootstrap.ResolveToConcrete[coreForm.ConcreteForm[T], coreForm.FormInstance](
						w, r, resolvers.FormResolver, v.Form,
					)
					if err != nil {
						panic(err)
					}
					return &form.FormPageInstance{
						ConcretePanelPage: v.ResolvablePanelPage.Resolve(panelPageCtx),
						Form:              formInstance,
					}, nil
				},
			), nil
		},
	)
}
