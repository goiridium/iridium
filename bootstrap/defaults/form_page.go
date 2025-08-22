package defaults

import (
	"github.com/asosick/iridium/bootstrap"
	coreForm "github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page/form"

	"net/http"
)

func RegisterFormPageResolver[T any]() {
	bootstrap.RegisterNamedResolver[form.FormPage[T]](bootstrap.FormPageResolver,
		func(w http.ResponseWriter, r *http.Request, v form.FormPage[T]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(func(w http.ResponseWriter, r *http.Request) (any, error) {
				//_ = v.ResolveActions(w, r)

				formInstance, err := bootstrap.ResolveToConcrete[coreForm.ConcreteForm[T], coreForm.FormInstance](w, r, bootstrap.FormResolver, v.Form)
				if err != nil {
					panic(err)
				}
				return &form.FormPageInstance{
					ConcretePanelPage: v.ResolvablePanelPage.Resolve(w, r),
					Form:              formInstance,
				}, nil
			}), nil
		})
}
