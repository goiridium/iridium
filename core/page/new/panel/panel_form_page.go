package panel

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page/new/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type PanelFormPage[T any] struct {
	panelPage PanelPageResolvable
	formPage  form.FormPage[T]
}

func (pfp *PanelFormPage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
	return bootstrap.MustResolveConcreteWithContext[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
		ctx, resolvers.FormPanelPageResolver, pfp,
	)
}

func (pfp *PanelFormPage[T]) RegisterRoutes(mux wrapper.IMux) {
	pfp.panelPage.RegisterRoutes(mux)
	pfp.formPage.RegisterRoutes(mux)
}
