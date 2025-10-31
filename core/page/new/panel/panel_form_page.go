package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	"github.com/iridiumgo/iridium/core/page/new/form"
)

type PanelFormPage[T any] struct {
	form.FormPage[T]
	panelPage PanelPageResolvable
}

func (pfp *PanelFormPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	formPageContent, _ := pfp.FormPage.GetComponent(w, r)

	return bootstrap.MustResolveTypedView(views.PanelPage, &PanelPageInstance{
		PanelPageConcrete: *pfp.panelPage.Resolve(context.NewPanelPageContext(r, w)),
		BasePageInstance: new2.BasePageInstance{
			Name:    pfp.Name,
			Slug:    pfp.Slug,
			Content: formPageContent,
		},
	}), nil
}

//func (pfp *PanelFormPage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
//	return bootstrap.MustResolveConcreteWithContext[*PanelFormPage[T], *PanelPageInstance, *context.PanelPageContext](
//		ctx, resolvers.FormPanelPageResolver, pfp,
//	)
//}
//
