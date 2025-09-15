package form

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	coreForm "github.com/asosick/iridium/core/form"
	page2 "github.com/asosick/iridium/core/page/panel"
)

func RegisterFormPageResolver[T any]() {
	// Build PanelPageContext from (w, r, v)
	bootstrap.RegisterContextFactory[*FormPage[T], *context.PanelPageContext](
		resolvers.FormPageResolver,
		func(w http.ResponseWriter, r *http.Request, _ *FormPage[T]) (*context.PanelPageContext, error) {
			return context.NewPanelPageContext(r, w), nil
		},
	)

	// Resolve FormPage[T] -> *FormPageInstance using the panel page context
	bootstrap.RegisterContextResolver[*FormPage[T], *FormPageInstance, *context.PanelPageContext](
		resolvers.FormPageResolver,
		func(panelCtx *context.PanelPageContext, v *FormPage[T]) (*FormPageInstance, error) {
			// Resolve the form concrete via the registry (uses its own FormSubmitContext)
			formInstance := *bootstrap.MustResolveConcreteWithRequest[*coreForm.FormResolvable[T], *coreForm.FormConcrete, *context.FormSubmitContext[T]](
				panelCtx.Writer, panelCtx.Request,
				resolvers.FormResolverFill, &v.Form,
			)

			// Resolve the panel container via the page resolver (uses the panel context)
			panel := page2.PanelPageConcrete(v.PanelPageResolvable.Resolve(panelCtx))

			return &FormPageInstance{
				PanelPageConcrete: panel,
				Form:              formInstance,
			}, nil
		},
	)
}
