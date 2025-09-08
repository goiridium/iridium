package typed

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	coreForm "github.com/asosick/iridium/core/form"
	page2 "github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/page/form"

	"net/http"
)

func RegisterFormPageResolver[T any]() {
	// Build PanelPageContext from (w, r, v)
	bootstrap.RegisterContextFactory[*form.FormPage[T], *context.PanelPageContext](
		resolvers.FormPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *form.FormPage[T]) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve FormPage[T] -> *FormPageInstance using the panel page context
	bootstrap.RegisterContextResolver[*form.FormPage[T], *form.FormPageInstance, *context.PanelPageContext](
		resolvers.FormPageResolver,
		func(panelCtx *context.PanelPageContext, v *form.FormPage[T]) (*form.FormPageInstance, error) {
			// Resolve the form concrete via the registry (uses its own FormSubmitContext)
			formInstance := *bootstrap.MustResolveConcreteWithRequest[*coreForm.FormResolvable[T], *coreForm.FormConcrete, *context.FormSubmitContext[T]](
				panelCtx.Writer, panelCtx.Request,
				resolvers.FormResolver, &v.Form,
			)

			// Resolve the panel container via the page resolver (uses the panel context)
			panel := page2.PanelPageConcrete(v.PanelPageResolvable.Resolve(panelCtx))

			return &form.FormPageInstance{
				PanelPageConcrete: panel,
				Form:              formInstance,
			}, nil
		},
	)
}
